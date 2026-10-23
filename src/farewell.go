package greet

import "fmt"

// Goodbye returns a farewell for name.
func Goodbye(name string) string {
	return fmt.Sprintf("Goodbye, %s.", name)
}
