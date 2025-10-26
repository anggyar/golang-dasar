package main

func main() {
	name := "Anggyar"

	switch name {
	case "Anggyar":
		println("Hello Anggyar")

	case "Muhamad":
		println("Hello Muhamad")

	default:
		println("Hello " + name)
	}

	switch length := len(name); length < 5 {
	case true:
		println("Terlalu pendek")
	case false:
		println("Panjang nama sudah benar")
	}

	length := len(name)
	switch {
	case length < 5:
		println("Terlalu pendek")

	case length > 20:
		println("Terlalu panjang")

	default:
		println("Panjang nama sudah benar")
	}
}
