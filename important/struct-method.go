package main

import "fmt"

type Customer struct {
	Name    string
	Address string
	Age     int
}

func (customer Customer) sayHello(name string) {
	fmt.Println("Hello "+name+", My name is ", customer.Name)
}
func main() {
	rully := Customer{Name: "Rully"}

	rully.sayHello("Agus")

	gian := Customer{Name: "Gian"}
	gian.sayHello("Anggyar")
}
