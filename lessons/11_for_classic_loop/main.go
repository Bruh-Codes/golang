package main

import "fmt"

func main() {

	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}

	N := 10
	sum := 0

	for i := 0; i <= N; i++ {
		sum = sum + 1
	}

	fmt.Println(sum)
}
