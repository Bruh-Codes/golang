package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {

	u := User{
		Name: "Bruh_Codes",
		Age:  100,
	}

	fmt.Println(u.Intro())

}

// value receiver means this method receives a copy of the user

func (u User) Intro() string {
	return fmt.Sprintf("Hi, I am %s", u.Name)
}
