package graphql

import (
	"strconv"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
)

var _ graphql.Scalar
var (
	// [graphql.Boolean]
	Boolean = &Scalar{
		name: "Boolean",
		ParseLiteral: func(valueAST ast.Value) any {
			switch valueAST := valueAST.(type) {
			case *ast.BooleanValue:
				return valueAST.Value
			}
			return nil
		},
	}
	// [graphql.Int]
	Int = &Scalar{
		name: "Int",
		ParseLiteral: func(valueAST ast.Value) any {
			switch valueAST := valueAST.(type) {
			case *ast.IntValue:
				if intValue, err := strconv.Atoi(valueAST.Value); err == nil {
					return intValue
				}
			}
			return nil
		}}
	// [graphql.Float]
	Float = &Scalar{
		name: "Float",
		ParseLiteral: func(valueAST ast.Value) any {
			switch valueAST := valueAST.(type) {
			case *ast.FloatValue:
				if floatValue, err := strconv.ParseFloat(valueAST.Value, 64); err == nil {
					return floatValue
				}
			case *ast.IntValue:
				if floatValue, err := strconv.ParseFloat(valueAST.Value, 64); err == nil {
					return floatValue
				}
			}
			return nil
		}}
	// [graphql.String]
	String = &Scalar{
		name: "String",
		ParseLiteral: func(valueAST ast.Value) any {
			switch valueAST := valueAST.(type) {
			case *ast.StringValue:
				return valueAST.Value
			}
			return nil
		},
	}
)
