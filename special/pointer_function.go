package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func ChangeAddressToIndonesia(address *Address) {
	address.Country = "Indonesia"
}

func main() {
	address := Address{}
	var alamat Address = Address{"New York", "New York", "USA"}

	// ChangeAddressToIndonesia(address) //Tanpa pointer, tidak merubah variabel asli
	ChangeAddressToIndonesia(&address)
	fmt.Println(address)
	ChangeAddressToIndonesia(&alamat)
	fmt.Println(alamat)
}
