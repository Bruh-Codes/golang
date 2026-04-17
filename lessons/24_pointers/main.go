package main

import "fmt"

func main() {
	// pointer store the memory address of any value

	// &x -> address of x (makes a pointer)
	// *p -> dereference (go to that address and read/write)

	score := 10
	fmt.Println("before:", score)

	addScore(&score)
	fmt.Println("after:", score)

}

func addScore(score *int) {
	*score += 5
}
