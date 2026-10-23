package greet

import "fmt"

// Hello returns a greeting for name.
func Hello(name string) string {
	return fmt.Sprintf("Hello there, %s!", name)
}

// Shout returns an excited greeting for name.
func Shout(name string) string {
	return fmt.Sprintf("HELLO, %s!!", name)
}
