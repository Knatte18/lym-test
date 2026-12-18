package main

import (
	"strings"
	"testing"
)

func TestComposeGreetingNames(t *testing.T) {
	longName := strings.Repeat("Bartholomew", 100)
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "surrounding spaces kept", name: "  Ada  ", want: "Hello,   Ada  !"},
		{description: "non-ASCII letter", name: "Zoë", want: "Hello, Zoë!"},
		{description: "very long name", name: longName, want: "Hello, " + longName + "!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ComposeGreeting(test.name); got != test.want {
				t.Errorf("ComposeGreeting(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestIsBlank(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        bool
	}{
		{description: "empty", name: "", want: true},
		{description: "spaces only", name: "   ", want: true},
		{description: "mixed whitespace only", name: " \t\n", want: true},
		{description: "named", name: "Ada", want: false},
		{description: "named with surrounding spaces", name: "  Ada  ", want: false},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := IsBlank(test.name); got != test.want {
				t.Errorf("IsBlank(%q) = %v, want %v", test.name, got, test.want)
			}
		})
	}
}

func TestIsEmptyName(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        bool
	}{
		{description: "empty", name: "", want: true},
		{description: "spaces only", name: "   ", want: true},
		{description: "tab and newline among spaces", name: " \t\n", want: false},
		{description: "named with surrounding spaces", name: "  Ada  ", want: false},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := IsEmptyName(test.name); got != test.want {
				t.Errorf("IsEmptyName(%q) = %v, want %v", test.name, got, test.want)
			}
		})
	}
}

func TestComposeGreeting(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Hello, Ada!"},
		{description: "empty", name: "", want: "Hello, world!"},
		{description: "whitespace-only", name: " \t\n", want: "Hello, world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ComposeGreeting(test.name); got != test.want {
				t.Errorf("ComposeGreeting(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestComposeFarewell(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Goodbye, Ada!"},
		{description: "empty", name: "", want: "Goodbye, world!"},
		{description: "whitespace-only", name: " \t\n", want: "Goodbye, world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ComposeFarewell(test.name); got != test.want {
				t.Errorf("ComposeFarewell(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestFarewellAddressesName(t *testing.T) {
	if got := Farewell("Ada"); got != "Goodbye, Ada!" {
		t.Errorf("Farewell(%q) = %q, want %q", "Ada", got, "Goodbye, Ada!")
	}
}

func TestComposeWelcome(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "Welcome, Ada!"},
		{description: "empty", name: "", want: "Welcome, world!"},
		{description: "whitespace-only", name: " \t\n", want: "Welcome, world!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ComposeWelcome(test.name); got != test.want {
				t.Errorf("ComposeWelcome(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestPraiseAddressesName(t *testing.T) {
	if got := Praise("Ada"); got != "Great job, Ada!" {
		t.Errorf("Praise(%q) = %q, want %q", "Ada", got, "Great job, Ada!")
	}
}

func TestShoutGreeting(t *testing.T) {
	tests := []struct {
		description string
		name        string
		want        string
	}{
		{description: "named", name: "Ada", want: "HELLO, ADA!"},
		{description: "empty", name: "", want: "HELLO, WORLD!"},
		{description: "whitespace-only", name: " \t\n", want: "HELLO, WORLD!"},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			if got := ShoutGreeting(test.name); got != test.want {
				t.Errorf("ShoutGreeting(%q) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}
