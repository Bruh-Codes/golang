package main

import "fmt"

func main() {
	//map[keyType]valueType

	ages := map[string]int{
		"bruh_codes": 19, "john": 35,
	}

	fmt.Println(ages["bruh_codes"], len(ages))

	// make(map[k]V)

	var scores map[string]int // nill map

	fmt.Println(scores, scores["a"])

	scores = make(map[string]int)

	scores["math"] = 90
	fmt.Println(scores)

	users := map[string]string{"u1": "dickson", "u2": "james"}

	fmt.Println((users))

	delete(users, "u1")
	delete(users, "u") // no errors

	fmt.Println((users))

}
