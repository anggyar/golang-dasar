package main

import "fmt"

func main() {
	const firstName string = "Anggyar";
	const lastName = "Yahya";

	const (
		middleName = "Muhamad";
		address = "Indonesia";
	)

	fmt.Println(firstName);
	fmt.Println(middleName);
	fmt.Println(lastName);
	fmt.Println(address);
}