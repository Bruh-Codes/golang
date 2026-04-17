package main

import "fmt"

func main() {
	views := []int{10, 20, 45, 60}
	total := 0

	for _, view := range views {
		total += view

	}
	fmt.Println(total)

}
