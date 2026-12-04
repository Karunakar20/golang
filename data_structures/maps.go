package data_structures

import "fmt"

func Maps() {
	// Maps are unordered collections of key-value pairs.
	// They provide fast lookups, additions, and deletions based on keys.

	users := map[string]string{
		"name": "Alice",
		"age":  "30",
		"city": "New York",
	}
	
	for _,user := range users{
		fmt.Println(user)
	}

}