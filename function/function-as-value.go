package main

import "fmt"

func getGoodbye(name string) string {
	return "Goodbye " + name
}
func main() {

	salamPerpisahan := getGoodbye //variable sekarang menjadi function
	fmt.Println(salamPerpisahan("Anggyar"))
}
