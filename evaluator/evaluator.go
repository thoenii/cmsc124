package evaluator

import (
	"cmsc124/parser"
	"cmsc124/scanner"
	"fmt"
)

// Error Handling

// RuntimeError carries the operator token so the report can include a line number.
type RuntimeError struct {
	Token   scanner.Token
	Message string
}

func (e RuntimeError) Error() string {
	return fmt.Sprintf("[line %d] Runtime error: %s", e.Token.Line, e.Message)
}

func checkNumberOperand(op scanner.Token, v Value) (float64, error) {
	if n, ok := v.(float64); ok {
		return n, nil
	}
	return 0, RuntimeError{op, "Operand must be a number."}
}

func checkNumberOperands(op scanner.Token, l, r Value) (float64, float64, error) {
	a, okA := l.(float64)
	b, okB := r.(float64)
	if okA && okB {
		return a, b, nil
	}
	return 0, 0, RuntimeError{op, "Operands must be numbers."}
}

// Expressions
func (i *Interpreter) Evaluate(expr parser.Expr) (Value, error) {
	switch e := expr.(type) {
	case parser.LiteralExpr:
		return e.Value, nil
	case parser.GroupingExpr:
		return i.Evaluate(e.Expression)
	case parser.UnaryExpr:
		right, err := i.Evaluate(e.Right)
		if err != nil {
			return nil, err
		}
		return unaryOp(e.Operator, right)
	case parser.LogicalExpr:
		left, err := i.Evaluate(e.Left)
		if err != nil {
			return nil, err
		}
		if e.Operator.Type == scanner.OR {
			if isTruthy(left) {
				return left, nil
			}
		} else { // AND
			if !isTruthy(left) {
				return left, nil
			}
		}
		return i.Evaluate(e.Right)
	case parser.BinaryExpr:
		left, err := i.Evaluate(e.Left)
		if err != nil {
			return nil, err
		}
		right, err := i.Evaluate(e.Right)
		if err != nil {
			return nil, err
		}
		return binaryOp(e.Operator, left, right)
	case parser.VariableExpr:
		return i.env.Get(e.Name)
	case parser.AssignExpr:
		value, err := i.Evaluate(e.Value)
		if err != nil {
			return nil, err
		}
		if err := i.env.Assign(e.Name, value); err != nil {
			return nil, err
		}
		return value, nil
	case parser.CallExpr:
		callee, err := i.Evaluate(e.Callee)
		if err != nil {
			return nil, err
		}
		args := make([]Value, 0, len(e.Arguments))
		for _, a := range e.Arguments {
			v, err := i.Evaluate(a)
			if err != nil {
				return nil, err
			}
			args = append(args, v)
		}
		fn, ok := callee.(Callable)
		if !ok {
			return nil, RuntimeError{e.Paren, "Can only call functions."}
		}
		if len(args) != fn.Arity() {
			return nil, RuntimeError{e.Paren,
				fmt.Sprintf("Expected %d arguments but got %d.", fn.Arity(), len(args))}
		}
		return fn.Call(i, args)
	default:
		return nil, fmt.Errorf("unsupported expression type: %T", expr)
	}
}

func unaryOp(op scanner.Token, right Value) (Value, error) {
	switch op.Type {
	case scanner.MINUS:
		n, err := checkNumberOperand(op, right)
		if err != nil {
			return nil, err
		}
		return 0 - n, nil // 0 - n so -0 never prints as "-0"
	case scanner.BANG:
		return !isTruthy(right), nil
	}
	return nil, RuntimeError{op, "Unknown unary operator."}
}

func binaryOp(op scanner.Token, left, right Value) (Value, error) {
	switch op.Type {
	case scanner.EQUAL_EQUAL:
		return isEqual(left, right), nil

	case scanner.BANG_EQUAL:
		return !isEqual(left, right), nil

	case scanner.PLUS:
		switch a := left.(type) {
		case string:
			switch b := right.(type) {
			case string:
				return a + b, nil
			}
		case float64:
			switch b := right.(type) {
			case float64:
				return a + b, nil
			}
		}
		return nil, RuntimeError{op, "Operands must be two numbers or two strings."}

	case scanner.MINUS, scanner.STAR, scanner.SLASH,
		scanner.GREATER, scanner.GREATER_EQUAL, scanner.LESS, scanner.LESS_EQUAL:

		// one check for every numbers-only operator
		a, b, err := checkNumberOperands(op, left, right)
		if err != nil {
			return nil, err
		}
		switch op.Type {
		case scanner.MINUS:
			return a - b, nil
		case scanner.STAR:
			return a * b, nil
		case scanner.SLASH:
			if b == 0 {
				return nil, RuntimeError{op, "Division by zero."}
			}
			return a / b, nil
		case scanner.GREATER:
			return a > b, nil
		case scanner.GREATER_EQUAL:
			return a >= b, nil
		case scanner.LESS:
			return a < b, nil
		case scanner.LESS_EQUAL:
			return a <= b, nil
		}
	}
	return nil, RuntimeError{op, "Unknown binary operator."}
}

// statement executions
func (i *Interpreter) Exec(stmt parser.Stmt) error {
	switch s := stmt.(type) {
	case parser.ExprStmt:
		_, err := i.Evaluate(s.Expression)
		return err

	case parser.PrintStatement:
		val, err := i.Evaluate(s.Expression)
		if err != nil {
			return err
		}
		fmt.Println(Stringify(val))
		return nil

	case parser.VarStmt:
		var value Value = uninitialized{}
		if s.Initializer != nil {
			v, err := i.Evaluate(s.Initializer)
			if err != nil {
				return err
			}
			value = v
		}
		i.env.Define(s.Name.Lexeme, value)
		return nil

	case parser.BlockStmt:
		return i.executeBlock(s.Statements, NewEnvironment(i.env))

	case parser.IfStmt:
		cond, err := i.Evaluate(s.Condition)
		if err != nil {
			return err
		}
		if isTruthy(cond) {
			return i.Exec(s.ThenBranch)
		}
		if s.ElseBranch != nil {
			return i.Exec(s.ElseBranch)
		}
		return nil

	case parser.WhileStmt:
		for {
			cond, err := i.Evaluate(s.Condition)
			if err != nil {
				return err
			}
			if !isTruthy(cond) {
				return nil
			}
			if err := i.Exec(s.Body); err != nil {
				return err
			}
		}

	case parser.ForStmt:
		// loop body: original body, then the increment
		var body parser.Stmt = s.Body
		if s.Increment != nil {
			body = parser.BlockStmt{Statements: []parser.Stmt{
				s.Body,
				parser.ExprStmt{Expression: s.Increment},
			}}
		}

		// missing condition means loop forever
		var cond parser.Expr = s.Condition
		if cond == nil {
			cond = parser.LiteralExpr{Value: true}
		}

		loop := parser.WhileStmt{Condition: cond, Body: body}

		// outer block: initializer, then the loop (keeps the loop variable scoped)
		var outer []parser.Stmt
		if s.Initializer != nil {
			outer = append(outer, s.Initializer)
		}
		outer = append(outer, loop)

		return i.Exec(parser.BlockStmt{Statements: outer})

	case parser.FunStmt:
		i.env.Define(s.Name.Lexeme, &UserFunction{Decl: s, Closure: i.env})
		return nil
	
	case parser.ReturnStmt:
		var value Value
		if s.Value != nil {
			v, err := i.Evaluate(s.Value)
			if err != nil {
				return err
			}
			value = v
		}
		return ReturnSignal{Value: value}
	}
	return fmt.Errorf("unsupported statement type: %T", stmt)
}

func (i *Interpreter) executeBlock(stmts []parser.Stmt, env *Environment) error {
	previous := i.env
	defer func() { i.env = previous }()
	i.env = env
	for _, st := range stmts {
		if err := i.Exec(st); err != nil {
			return err
		}
	}
	return nil
}
