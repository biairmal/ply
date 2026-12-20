// Package greet makes greetings.
package greet

// Hello greets name, or everyone when name is empty.
func Hello(name string) string {
	if name == "" {
		name = "everyone"
	}
	greeting := "Hello, "
	greeting += name
	return greeting
}
