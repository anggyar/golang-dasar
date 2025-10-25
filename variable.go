package main

import "fmt"
func main() {
	var name string;
	fullName := "Gian Ganteng";

	name = "Anggyar Muhamad Yahya";
	fmt.Println(name);

	name = "Anggyar";
	fmt.Println(name);

	fmt.Println(fullName);

	var (
		firstName = "Anggyar";
		middleName = "Muhamad";
		lastName = "Yahya";
	)

	fmt.Println(firstName);
	fmt.Println(middleName);
	fmt.Println(lastName);

}