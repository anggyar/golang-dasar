package main

import "fmt"

func getHello(name string) string {
	return "Hello " + name
}
func main() {
	result := getHello("Anggyar")
	result2 := getHello("Muhamad")

	fmt.Println(result)
	fmt.Println(result2)
	fmt.Println(getHello("Yahya"))
}
