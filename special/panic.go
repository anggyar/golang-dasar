package main

import "fmt"

func endApp() {
	fmt.Println("Applicaiton Ended")
	messageError := recover()
	fmt.Println("Terjadi panic dengan pesan:", messageError)
}

func runApp(error bool) {
	defer endApp()

	if error {
		panic("UPPSS ERROR")
	}

}

func main() {
	runApp(true)
	fmt.Println("Anggyar")
}
