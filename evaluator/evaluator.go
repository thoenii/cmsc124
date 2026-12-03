package evaluator

import (
	"cmsc124/parser"
	"cmsc124/scanner"
	"fmt"
)

// RuntimeError carries the offending token so the report can include a line number.
type RuntimeError struct {
	Token   scanner.Token
	Message string
}

// Error formats the message as "[line N] Runtime error: ...".
func (e RuntimeError) Error() string {
	return fmt.Sprintf("[line %d] Runtime error: %s", e.Token.Line, e.Message)
}

// checkNumberOperand returns v as a number, or a runtime error at op.
func checkNumberOperand(op scanner.Token, v Value) (float64, error) {
	n, ok := v.(float64)
	if ok {
		return n, nil
	}
	return 0, RuntimeError{op, "Operand must be a number."}
}

// checkNumberOperands returns both values as numbers, or a runtime error at op.
func checkNumberOperands(op scanner.Token, l, r Value) (float64, float64, error) {
	a, okA := l.(float64)
	b, okB := r.(float64)
	if okA && okB {
		return a, b, nil
	}
	return 0, 0, RuntimeError{op, "Operands must be numbers."}
}

// Evaluate computes the value of an expression, evaluating operands left to right.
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
		return i.evaluateLogical(e)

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
		err = i.env.Assign(e.Name, value)
		if err != nil {
			return nil, err
		}
		return value, nil

	case parser.CallExpr:
		return i.evaluateCall(e)

	default:
		return nil, fmt.Errorf("unsupported expression type: %T", expr)
	}
}

// evaluateLogical short-circuits and returns the deciding operand, not a strict boolean.
// The right side is only evaluated when the left side does not decide the result.
func (i *Interpreter) evaluateLogical(e parser.LogicalExpr) (Value, error) {
	left, err := i.Evaluate(e.Left)
	if err != nil {
		return nil, err
	}

	if e.Operator.Type == scanner.OR && isTruthy(left) {
		return left, nil
	}
	if e.Operator.Type == scanner.AND && !isTruthy(left) {
		return left, nil
	}
	return i.Evaluate(e.Right)
}

// evaluateCall evaluates the callee and arguments, then runs the callable and arity
// checks once, so user functions and natives are treated identically.
func (i *Interpreter) evaluateCall(e parser.CallExpr) (Value, error) {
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
		message := fmt.Sprintf("Expected %d arguments but got %d.", fn.Arity(), len(args))
		return nil, RuntimeError{e.Paren, message}
	}
	return fn.Call(i, args)
}

// unaryOp applies "-" or "!" to an evaluated operand.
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

// binaryOp applies an arithmetic, comparison, or equality operator to two evaluated operands.
func binaryOp(op scanner.Token, left, right Value) (Value, error) {
	switch op.Type {
	case scanner.EQUAL_EQUAL:
		return isEqual(left, right), nil

	case scanner.BANG_EQUAL:
		return !isEqual(left, right), nil

	case scanner.PLUS:
		return addValues(op, left, right)

	case scanner.MINUS, scanner.STAR, scanner.SLASH,
		scanner.GREATER, scanner.GREATER_EQUAL, scanner.LESS, scanner.LESS_EQUAL:
		return numberOp(op, left, right)
	}
	return nil, RuntimeError{op, "Unknown binary operator."}
}

// addValues adds two numbers or concatenates two strings, and rejects anything else.
func addValues(op scanner.Token, left, right Value) (Value, error) {
	leftNum, leftIsNum := left.(float64)
	rightNum, rightIsNum := right.(float64)
	if leftIsNum && rightIsNum {
		return leftNum + rightNum, nil
	}

	leftStr, leftIsStr := left.(string)
	rightStr, rightIsStr := right.(string)
	if leftIsStr && rightIsStr {
		return leftStr + rightStr, nil
	}

	return nil, RuntimeError{op, "Operands must be two numbers or two strings."}
}

// numberOp handles every numbers-only operator, with one shared operand check.
func numberOp(op scanner.Token, left, right Value) (Value, error) {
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
	return nil, RuntimeError{op, "Unknown binary operator."}
}

// Exec runs one statement. A return statement comes back as a ReturnSignal
// error, which unwinds every frame until the enclosing call catches it.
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
		return i.execIf(s)

	case parser.WhileStmt:
		return i.execWhile(s)

	case parser.ForStmt:
		return i.Exec(desugarFor(s))

	case parser.FunStmt:
		// Closure is captured after Define runs, so the function can see itself and recurse.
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

// execIf runs exactly one branch, or nothing when the condition is falsey and there is no else.
func (i *Interpreter) execIf(s parser.IfStmt) error {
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
}

// execWhile checks the condition before every pass, so a falsey start runs the body zero times.
func (i *Interpreter) execWhile(s parser.WhileStmt) error {
	for {
		cond, err := i.Evaluate(s.Condition)
		if err != nil {
			return err
		}
		if !isTruthy(cond) {
			return nil
		}

		err = i.Exec(s.Body)
		if err != nil {
			return err
		}
	}
}

// desugarFor rewrites a for loop as a block holding the initializer and a while loop.
// The outer block keeps the loop variable from leaking into the enclosing scope.
func desugarFor(s parser.ForStmt) parser.Stmt {
	var body parser.Stmt = s.Body
	if s.Increment != nil {
		body = parser.BlockStmt{Statements: []parser.Stmt{
			s.Body,
			parser.ExprStmt{Expression: s.Increment},
		}}
	}

	var cond parser.Expr = s.Condition
	if cond == nil {
		cond = parser.LiteralExpr{Value: true}
	}

	var outer []parser.Stmt
	if s.Initializer != nil {
		outer = append(outer, s.Initializer)
	}
	outer = append(outer, parser.WhileStmt{Condition: cond, Body: body})

	return parser.BlockStmt{Statements: outer}
}

// executeBlock runs stmts in env, then restores the previous environment
// even if a statement fails or returns.
func (i *Interpreter) executeBlock(stmts []parser.Stmt, env *Environment) error {
	previous := i.env
	defer func() {
		i.env = previous
	}()

	i.env = env
	for _, st := range stmts {
		err := i.Exec(st)
		if err != nil {
			return err
		}
	}
	return nil
}
