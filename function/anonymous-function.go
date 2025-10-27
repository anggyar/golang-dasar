// TODO: Pelajari lagi lebih lanjut tentang anonymous function di Golang
package main

import "fmt"

type Blacklist func(string) bool

func registerUser(name string, blacklist Blacklist) {
	if blacklist(name) {
		fmt.Println("Kena Blok ente")
	} else {
		fmt.Println("Selamat datang ", name)
	}
}
func main() {
	username := "Anggyar"
	blacklisted := func(name string) bool {
		return name == "Bacot"
	}
	registerUser(username, blacklisted)
	registerUser("Bacot", blacklisted)
}
