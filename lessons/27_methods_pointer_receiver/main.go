package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {

	u := User{Name: "Bruh_codes", Age: 13}

	fmt.Println(u.Age)

	u.Birthday()

	fmt.Println("after", u.Age)

}

func (u *User) Birthday() {
	u.Age++

}
