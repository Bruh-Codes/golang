package main

import (
	"errors"
	"fmt"
)

func main() {

	fmt.Println("Case 1: success")
	err := doWork(true)

	if err != nil {
		fmt.Println("error", err)
	}

	fmt.Println("Case 1:fail early")
	if err := doWork(false); err != nil {
		fmt.Println("error", err)
	}

}

func doWork(success bool) error {

	//resource related work
	// start message -> resources acquired
	// cleanup message -> resources released

	fmt.Println("start: resource acquired")

	//defer will guarantee this runs at the end of this func

	defer fmt.Println("cleanup:resource released")

	if !success {
		return errors.New("something went wrong. i am returning early")
	}
	fmt.Println("work:doing something important")
	fmt.Println("work:this work is done")

	return nil

}
