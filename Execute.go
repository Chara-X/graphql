package graphql

import (
	"context"
	"reflect"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
)

var _ = graphql.Execute

// [graphql.Execute]
func Execute(selfType Type, self any, selector *ast.SelectionSet, ctx context.Context) any {
	switch selfType := selfType.(type) {
	case *Scalar:
		return self
	case *Object:
		obj := map[string]any{}
		for _, selector := range selector.Selections {
			selector, args := selector.(*ast.Field), map[string]any{}
			for _, arg := range selector.Arguments {
				switch argType := selfType.Fields[selector.Name.Value].Args[arg.Name.Value].(type) {
				case *Scalar:
					args[arg.Name.Value] = argType.ParseLiteral(arg.Value)
				default:
					panic("not implemented")
				}
			}
			field, err := selfType.Fields[selector.Name.Value].Resolve(self, args, ctx)
			if err != nil {
				panic(err)
			}
			obj[selector.Name.Value] = Execute(selfType.Fields[selector.Name.Value].Type, field, selector.SelectionSet, ctx)
		}
		return obj
	case *List:
		val, li := reflect.ValueOf(self), []any{}
		for i := 0; i < val.Len(); i++ {
			li = append(li, Execute(selfType.OfType, val.Index(i).Interface(), selector, ctx))
		}
		return li
	default:
		panic("not implemented")
	}
}
