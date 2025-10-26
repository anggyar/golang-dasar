package main

func main() {
	name := "Budi"

	if name == "Anggyar" {
		println("Hello Anggyar")
	} else if name == "Muhamad" {
		println("Hello Muhamad")
	} else {
		println("Hello " + name)
	}

	if length := len(name); length > 5 {
		println("Terlalu panjang")
	} else {
		println("Nama sudah benar")
	}
}
