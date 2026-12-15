package main

import "strings"

// ComposeGreeting returns a greeting for name, using "world" when name is empty or whitespace.
func ComposeGreeting(name string) string {
	if strings.TrimSpace(name) == "" {
		name = "world"
	}
	return "Hello, " + name + "!"
}

// ShoutGreeting returns the greeting for name upper-cased, using "world" when name is empty or whitespace.
func ShoutGreeting(name string) string {
	return strings.ToUpper(ComposeGreeting(name))
}
