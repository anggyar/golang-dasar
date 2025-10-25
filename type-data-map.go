package main

import "fmt"

func main() {
	person := map[string]string{
		"name":    "Anggyar Muhamad Yahya",
		"address": "Dumai",
	}

	fmt.Println(person["name"])
	fmt.Println(person["address"])

	// menambahkan data baru
	book := make(map[string]string)

	book["title"] = "Belajar Golang"
	book["author"] = "Anggyar Muhamad Yahya"
	book["ups"] = "salah data"
	fmt.Println(book["title"])
	fmt.Println(book["author"])

	fmt.Println(book)

	delete(book, "ups")
	fmt.Println(book)
}
