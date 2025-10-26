package main

import "fmt"

func multipleValue() (string, string) {
	return "Anggyar", "Muhamad"
}

func main() {
	firstName, lastName := multipleValue()

	fmt.Println(firstName)
	fmt.Println(lastName)
}
