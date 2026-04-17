package main

import (
	"fmt"
	"strings"
)

func main() {

	firstName := "Bruh"
	lastName := "_Codes"
	fullName := firstName + "" + lastName

	fmt.Println(fullName)
	fmt.Println(strings.ToUpper(fullName))
}
