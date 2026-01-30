package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name  string  `json:"name"`
	Age   *int    `json:"age,omitempty"`   // optional field
	Email *string `json:"email,omitempty"` // optional field
}

func main() {
	// Before Go 1.26: need helper function or temporary variable
	age := 30
	email := "alice@example.com"
	userOld := User{
		Name:  "Alice",
		Age:   &age,
		Email: &email,
	}

	// Go 1.26: new(expr) creates a pointer to the value
	userNew := User{
		Name:  "Bob",
		Age:   new(25),
		Email: new("bob@example.com"),
	}

	printJSON("Old style:", userOld)
	printJSON("New style:", userNew)
}

func printJSON(label string, v any) {
	b, _ := json.Marshal(v)
	fmt.Println(label, string(b))
}
