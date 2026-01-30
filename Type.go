package graphql

import (
	"fmt"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
)

var _ graphql.Type

// [graphql.Type]
type Type interface{ Name() string }

// [graphql.Scalar]
type Scalar struct {
	name         string
	ParseLiteral func(valueAST ast.Value) any
}

// [graphql.NewScalar]
func NewScalar(name string) *Scalar { return &Scalar{name: name} }

// [graphql.Scalar.Name]
func (s *Scalar) Name() string { return s.name }

// [graphql.Object]
type Object struct {
	name   string
	Fields map[string]*Field
}

// [graphql.NewObject]
func NewObject(name string) *Object { return &Object{name: name} }

// [graphql.Object.Name]
func (o *Object) Name() string { return o.name }

// [graphql.List]
type List struct{ OfType Type }

// [graphql.List.Name]
func (l *List) Name() string { return fmt.Sprintf("[%v]", l.OfType) }
