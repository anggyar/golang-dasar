package main

import "fmt"

// kalau tipe data sama semua, bisa tipe nya di letakkan di akhir parameter.
// kalau tidak, harus di tulis satu2 -> func sayHello(firstName string, lastName string) {}
func getFullName() (firstName, lastName string) {
	firstName = "Udin"
	lastName = "Sedunia"

	return firstName, lastName
}
func main() {
	namaAwal, namaAkhir := getFullName()
	fmt.Println(namaAwal)
	fmt.Println(namaAkhir)
}
