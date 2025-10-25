package main

import "fmt"

func main() {
	name1 := "Anggy"
	name2 := "Anggy"

	var result bool = name1 == name2
	fmt.Println(result)

	nilai1 := 10
	nilai2 := 20

	var hasil bool = nilai1 > nilai2
	fmt.Println("nilai 1", nilai1)
	fmt.Println("nilai 2", nilai2)

	fmt.Println("nilai1 > nilai2 ? ", hasil)
}
