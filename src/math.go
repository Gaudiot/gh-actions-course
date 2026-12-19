package src

import (
	"fmt"
	"os"
)

// add two numbers
func Add(a, b int) int {
	value, exists := os.LookupEnv("API_KEY")
	if exists {
		fmt.Println("NO API_KEY")
	} else {
		fmt.Printf("API_KEY IS: %s\n", value)
	}
	return a + b
}
