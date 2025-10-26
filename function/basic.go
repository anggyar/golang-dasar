package main

import "fmt"

func HelloWorld(firtName string, lastName string) {
	fmt.Println("Hello, World! from", firtName, lastName)
}

func main() {
	HelloWorld("Anggyar", "Muhamad")
	HelloWorld("Yahya", "Putra")
}
