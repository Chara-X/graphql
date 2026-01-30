package graphql_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Chara-X/graphql"
)

type User struct {
	Name      string
	Age       int
	AddressID string
}
type Address struct {
	ID      string
	Country string
	City    string
}

func ExampleDo() {
	users := []User{
		{Name: "Alice", Age: 25, AddressID: "1"},
		{Name: "Bob", Age: 30, AddressID: "1"},
		{Name: "Charlie", Age: 35, AddressID: "2"},
		{Name: "David", Age: 28, AddressID: "3"},
	}
	addresses := []Address{
		{ID: "1", Country: "USA", City: "New York"},
		{ID: "2", Country: "Canada", City: "Toronto"},
		{ID: "3", Country: "USA", City: "Boston"},
	}
	userType, addressType := graphql.NewObject("User"), graphql.NewObject("Address")
	addressType.Fields = map[string]*graphql.Field{
		"id": {
			Type: graphql.String,
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				return self.(Address).ID, nil
			},
		},
		"country": {
			Type: graphql.String,
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				return self.(Address).Country, nil
			},
		},
		"city": {
			Type: graphql.String,
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				return self.(Address).City, nil
			},
		},
		"users": {
			Type: &graphql.List{userType},
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				addr := self.(Address)
				var res []User
				for _, user := range users {
					if user.AddressID == addr.ID {
						res = append(res, user)
					}
				}
				return res, nil
			},
		},
	}
	userType.Fields = map[string]*graphql.Field{
		"name": {
			Type: graphql.String,
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				return self.(User).Name, nil
			},
		},
		"age": {
			Type: graphql.Int,
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				return self.(User).Age, nil
			},
		},
		"addressId": {
			Type: graphql.String,
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				return self.(User).AddressID, nil
			},
		},
		"address": {
			Type: addressType,
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				user := self.(User)
				for _, addr := range addresses {
					if addr.ID == user.AddressID {
						return addr, nil
					}
				}
				return nil, nil
			},
		},
	}
	queryType := graphql.NewObject("Query")
	queryType.Fields = map[string]*graphql.Field{
		"getUsersByAgeAndCity": {
			Type: &graphql.List{userType},
			Args: map[string]graphql.Type{
				"age":  graphql.Int,
				"city": graphql.String,
			},
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				age, _ := args["age"].(int)
				city, _ := args["city"].(string)
				var res []User
				for _, user := range users {
					if user.Age == age {
						for _, addr := range addresses {
							if addr.ID == user.AddressID && addr.City == city {
								res = append(res, user)
								break
							}
						}
					}
				}
				return res, nil
			},
		},
		"getAddressesByUserAge": {
			Type: &graphql.List{addressType},
			Args: map[string]graphql.Type{
				"minAge": graphql.Int,
			},
			Resolve: func(self any, args map[string]any, ctx context.Context) (any, error) {
				minAge, _ := args["minAge"].(int)
				var res []Address
				for _, addr := range addresses {
					found := false
					for _, user := range users {
						if user.AddressID == addr.ID && user.Age > minAge {
							found = true
							break
						}
					}
					if found {
						res = append(res, addr)
					}
				}
				return res, nil
			},
		},
	}
	var query string
	query = `
		query {
			getUsersByAgeAndCity(age: 25, city: "New York") {
				name
				age
				address {
					country
					city
				}
			}
		}
	`
	var out []byte
	out, _ = json.MarshalIndent(graphql.Do(queryType, query, context.Background()), "", "  ")
	fmt.Println(string(out))
	query = `
		query {
			getAddressesByUserAge(minAge: 29) {
				id
				country
				city
				users {
					name
					age
				}
			}
		}
	`
	out, _ = json.MarshalIndent(graphql.Do(queryType, query, context.Background()), "", "  ")
	fmt.Println(string(out))
	// Output:
	// {
	//   "getUsersByAgeAndCity": [
	//     {
	//       "address": {
	//         "city": "New York",
	//         "country": "USA"
	//       },
	//       "age": 25,
	//       "name": "Alice"
	//     }
	//   ]
	// }
	// {
	//   "getAddressesByUserAge": [
	//     {
	//       "city": "New York",
	//       "country": "USA",
	//       "id": "1",
	//       "users": [
	//         {
	//           "age": 25,
	//           "name": "Alice"
	//         },
	//         {
	//           "age": 30,
	//           "name": "Bob"
	//         }
	//       ]
	//     },
	//     {
	//       "city": "Toronto",
	//       "country": "Canada",
	//       "id": "2",
	//       "users": [
	//         {
	//           "age": 35,
	//           "name": "Charlie"
	//         }
	//       ]
	//     }
	//   ]
	// }
}
