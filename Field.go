package graphql

import (
	"context"

	"github.com/graphql-go/graphql"
)

var _ graphql.Field

// [graphql.Field]
type Field struct {
	Name    string
	Type    Type
	Args    map[string]Type
	Resolve func(self any, args map[string]any, ctx context.Context) (any, error)
}
