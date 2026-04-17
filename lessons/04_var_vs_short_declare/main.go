package main

import "fmt"

func main() {
	var city string
	city = "London" // inferred to string

	fmt.Println(city)

	// ============short declare=============

	city2 := "China"
	fmt.Println(city2)

	//
	//

	likes, comments := 10, 30

	fmt.Println(likes, comments)

}
