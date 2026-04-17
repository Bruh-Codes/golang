package main

import "fmt"

// struct groups related fields into one type

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

func main() {
	u1 := User{
		ID:    1,
		Name:  "Bruh_Codes",
		Email: "kamasahdickson20@gmail.com",
		Age:   100,
	}

	u1.Age = 200

	//struct fields are mutable by default

	fmt.Println(u1, u1.Email, u1.ID)

	u2 := User{
		Name:  "John",
		Email: "Dsd",
	}

	fmt.Println("second user", u2)

}
