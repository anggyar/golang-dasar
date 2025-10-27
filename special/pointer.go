package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	address1 := Address{"Subang", "West Java", "Indonesia"}

	// var address2 *Address = &address1
	address2 := &address1

	address2.City = "Bandung"

	fmt.Println(address1)
	fmt.Println(address2)

	var alamat1 *Address = new(Address)
	var alamat2 *Address = alamat1

	alamat2.Country = "USA"

	fmt.Println(alamat1)
	fmt.Println(alamat2)
}
