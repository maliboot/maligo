package mbast

import "go/ast"

// Type 节点类型。
type Type int

const (
	InterfaceType Type = iota
	StructType
	FuncType
	UnknownType
)

// TypeFromString 把字符串转成 Type。
func TypeFromString(str string) Type {
	switch str {
	case "InterfaceType":
		return InterfaceType
	case "StructType":
		return StructType
	default:
		return UnknownType
	}
}

// TypeFromExpr 从 AST 表达式判断 Type。
func TypeFromExpr(expr ast.Expr) Type {
	switch expr.(type) {
	case *ast.InterfaceType:
		return InterfaceType
	case *ast.StructType:
		return StructType
	case *ast.FuncType:
		return FuncType
	default:
		return UnknownType
	}
}
