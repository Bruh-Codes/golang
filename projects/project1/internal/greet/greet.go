package greet

import "strings"

//exported functions starts with capital letter so that it can be used in other modules or packages

func Hello(name string) string {

	clean := normalizeName(name)

	return "Hello," + clean

}

func normalizeName(name string) string {
	n := strings.TrimSpace(name)

	if name == "" {
		return "Guest"
	}

	return strings.ToUpper(n)
}
