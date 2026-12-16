package main

import "strings"

// defaultName returns "world" when name is empty or whitespace, and name otherwise.
func defaultName(name string) string {
	if strings.TrimSpace(name) == "" {
		return "world"
	}
	return name
}

// ComposeGreeting returns a greeting for name, using "world" when name is empty or whitespace.
func ComposeGreeting(name string) string {
	return "Hello, " + defaultName(name) + "!"
}

// ComposeFarewell returns a farewell for name, using "world" when name is empty or whitespace.
func ComposeFarewell(name string) string {
	return "Goodbye, " + defaultName(name) + "!"
}

// Farewell returns a farewell for name, using "world" when name is empty or whitespace.
func Farewell(name string) string {
	return ComposeFarewell(name)
}

// ComposeWelcome returns a welcome for name, using "world" when name is empty or whitespace.
func ComposeWelcome(name string) string {
	return "Welcome, " + defaultName(name) + "!"
}

// ShoutGreeting returns the greeting for name upper-cased, using "world" when name is empty or whitespace.
func ShoutGreeting(name string) string {
	return strings.ToUpper(ComposeGreeting(name))
}
