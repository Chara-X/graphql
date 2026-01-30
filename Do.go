package graphql

import (
	"context"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	"github.com/graphql-go/graphql/language/source"
)

var _ = graphql.Do

// [graphql.Do]
func Do(queryType *Object, requestString string, ctx context.Context) any {
	document, err := parser.Parse(parser.ParseParams{Source: source.NewSource(&source.Source{Body: []byte(requestString)})})
	if err != nil {
		panic(err)
	}
	return Execute(queryType, map[string]any{}, document.Definitions[0].(*ast.OperationDefinition).SelectionSet, ctx)
}
