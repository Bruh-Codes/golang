package main

import "fmt"

func main() {

	views1 := 1000
	views2 := 2000

	likes := 10

	likes++
	likes++

	totalViews := views1 + views2
	fmt.Println(totalViews)
	fmt.Println(likes)

	rating1 := 4.5
	rating2 := 5.1

	avgRating := (rating1 + rating2) / 2
	fmt.Println(avgRating)

}
