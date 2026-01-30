# graphql

## Example

Customize a map scalar type.

```go
mapType := graphql.NewScalar("Map")
mapType.ParseLiteral = func(valueAST ast.Value) any {
    args := map[string]any{}
    switch valueAST := valueAST.(type) {
    case *ast.ObjectValue:
        for _, field := range valueAST.Fields {
            args[field.Name.Value] = field.Value.GetValue()
        }
    }
    return args
}
```
