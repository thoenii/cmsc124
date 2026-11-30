package parser

import (
	"cmsc124/scanner"
	"fmt"
	"strconv"
	"strings"
)

// Program is the root of the AST: one node holding every top-level statement.
type Program struct {
	Statements []Stmt
}

// ---------- Interfaces ----------

// Expr is implemented by every expression node in the AST.
type Expr interface {
	exprNode()
}

// Stmt is implemented by every statement node in the AST.
type Stmt interface {
	stmtNode()
}

// ---------- Statements ----------

// BlockStmt is a block of statements, e.g. `{ stmt1; stmt2; }`
type BlockStmt struct {
	Statements []Stmt
}

// IfStmt represents an if statement
type IfStmt struct {
	Condition  Expr
	ThenBranch Stmt
	ElseBranch Stmt // nil if there is no else branch
}

// ForStmt
type ForStmt struct {
	Initializer Stmt
	Condition   Expr
	Increment   Expr
	Body        Stmt
}

// WhileStmt
type WhileStmt struct {
	Condition Expr
	Body      Stmt
}

// VarStmt declares a variable, e.g. `let x = 5;`
type VarStmt struct {
	Name        scanner.Token
	Initializer Expr // nil when there is no "= ..."
}

// ExprStmt is an expression followed by ";"
type ExprStmt struct {
	Expression Expr
}

// PrintStatement prints a value, e.g. `print(x * 2);`
type PrintStatement struct {
	Expression Expr
}

func (ForStmt) stmtNode()        {}
func (WhileStmt) stmtNode()      {}
func (BlockStmt) stmtNode()      {}
func (IfStmt) stmtNode()         {}
func (VarStmt) stmtNode()        {}
func (ExprStmt) stmtNode()       {}
func (PrintStatement) stmtNode() {}

// ---------- Expressions ----------

// LiteralExpr holds a literal value (number, string, boolean, or none).
type LiteralExpr struct {
	Value interface{}
}

// VariableExpr is a variable being used, like x in `x + 1`.
type VariableExpr struct {
	Name scanner.Token
}

// GroupingExpr is an expression inside parentheses.
type GroupingExpr struct {
	Expression Expr
}

// UnaryExpr is an operation with one operand, e.g. `-x`.
type UnaryExpr struct {
	Operator scanner.Token
	Right    Expr
}

// BinaryExpr is an operation with two operands, e.g. `a + b`.
type BinaryExpr struct {
	Left     Expr
	Operator scanner.Token
	Right    Expr
}

// AssignExpr assigns a value to an existing variable, e.g. `x = 10`.
type AssignExpr struct {
	Name  scanner.Token
	Value Expr
}

// LogicalExpr is `left and right` or `left or right`. It is separate from
// BinaryExpr because it short-circuits, so the evaluator must not evaluate the right side up front.
type LogicalExpr struct {
	Left     Expr
	Operator scanner.Token
	Right    Expr
}

func (LiteralExpr) exprNode()  {}
func (VariableExpr) exprNode() {}
func (GroupingExpr) exprNode() {}
func (UnaryExpr) exprNode()    {}
func (BinaryExpr) exprNode()   {}
func (AssignExpr) exprNode()   {}
func (LogicalExpr) exprNode()  {}

// ---------- Functions ----------
// FunStmt declares a function, e.g. `fn add(a, b) { ... }`
type FunStmt struct {
	Name   scanner.Token
	Params []scanner.Token
	Body   []Stmt
}

// ReturnStmt is `return expr;` (Value is nil for a bare `return;`)
type ReturnStmt struct {
	Keyword scanner.Token
	Value   Expr
}

// CallExpr is a call: any expression followed by (arguments).
type CallExpr struct {
	Callee    Expr
	Paren     scanner.Token // closing ')', used for error line numbers
	Arguments []Expr
}

func (FunStmt) stmtNode()    {}
func (ReturnStmt) stmtNode() {}
func (CallExpr) exprNode()   {}

// ---------- Printing ----------

// PrintProgram prints one line per top-level statement, so the --parse
// output contains one AST representation per top-level statement.
func PrintProgram(prog Program) string {
	lines := make([]string, 0, len(prog.Statements))
	for _, s := range prog.Statements {
		lines = append(lines, PrintStmt(s))
	}
	return strings.Join(lines, "\n")
}

// PrintStmt converts a statement into its string representation.
func PrintStmt(stmt Stmt) string {
	switch s := stmt.(type) {
	case VarStmt:
		if s.Initializer == nil {
			return "(var " + string(s.Name.Lexeme) + ")"
		}
		return "(var " + string(s.Name.Lexeme) + " " + PrintExpr(s.Initializer) + ")"

	case ExprStmt:
		return PrintExpr(s.Expression)

	case PrintStatement:
		return "(print " + PrintExpr(s.Expression) + ")"

	case BlockStmt:
		out := "(block"
		for _, inner := range s.Statements {
			out += " " + PrintStmt(inner)
		}
		return out + ")"

	case IfStmt:
		out := "(if " + PrintExpr(s.Condition) + " " + PrintStmt(s.ThenBranch)
		if s.ElseBranch != nil {
			out += " " + PrintStmt(s.ElseBranch)
		}
		return out + ")"

	case WhileStmt:
		return "(while " + PrintExpr(s.Condition) + " " + PrintStmt(s.Body) + ")"

	case ForStmt:
		init, cond, incr := "_", "_", "_"
		if s.Initializer != nil {
			init = PrintStmt(s.Initializer)
		}
		if s.Condition != nil {
			cond = PrintExpr(s.Condition)
		}
		if s.Increment != nil {
			incr = PrintExpr(s.Increment)
		}
		return "(for " + init + " " + cond + " " + incr + " " + PrintStmt(s.Body) + ")"

	case FunStmt:
		out := "(fun " + string(s.Name.Lexeme) + " ("
		for idx, p := range s.Params {
			if idx > 0 {
				out += " "
			}
			out += string(p.Lexeme)
		}
		out += ")"
		for _, inner := range s.Body {
			out += " " + PrintStmt(inner)
		}
		return out + ")"

	case ReturnStmt:
		if s.Value == nil {
			return "(return)"
		}
		return "(return " + PrintExpr(s.Value) + ")"

	default:
		return ""
	}
}

// PrintExpr converts an expression into its string representation.
func PrintExpr(expr Expr) string {
	switch e := expr.(type) {
	case LiteralExpr:
		return printLiteral(e.Value)

	case VariableExpr:
		return string(e.Name.Lexeme)

	case GroupingExpr:
		return "(group " + PrintExpr(e.Expression) + ")"

	case UnaryExpr:
		return "(" + string(e.Operator.Lexeme) + " " + PrintExpr(e.Right) + ")"

	case BinaryExpr:
		return "(" + string(e.Operator.Lexeme) + " " +
			PrintExpr(e.Left) + " " +
			PrintExpr(e.Right) + ")"

	case AssignExpr:
		return "(= " + string(e.Name.Lexeme) + " " + PrintExpr(e.Value) + ")"

	case LogicalExpr:
		return "(" + string(e.Operator.Lexeme) + " " +
			PrintExpr(e.Left) + " " +
			PrintExpr(e.Right) + ")"

	case CallExpr:
		out := "(call " + PrintExpr(e.Callee)
		for _, a := range e.Arguments {
			out += " " + PrintExpr(a)
		}
		return out + ")"

	default:
		return ""
	}
}

// printLiteral formats a literal based on its actual value type.
func printLiteral(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case float64:
		s := strconv.FormatFloat(v, 'f', -1, 64) // shortest exact form
		if !strings.Contains(s, ".") {
			s += ".0" // 2 -> 2.0, but 3.14 stays 3.14
		}
		return s
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}
