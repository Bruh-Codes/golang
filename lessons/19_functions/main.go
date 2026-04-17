package main

import "fmt"

func add(a int, b int) int {
	return a + b

}

func SumAndProduct(a int, b int) (int, int) {
	sum := a + b
	product := a * b

	return sum, product
}

func main() {
	sum1 := add(10, 20)
	s, p := SumAndProduct(6, 6)

	fmt.Println(sum1)
	fmt.Println(s, p)

	onlySum, _ := SumAndProduct(6, 6)

	fmt.Println(onlySum)

}
