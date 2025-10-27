package main

func logging() {
	println("Logging ended")
}

func runApplication() {
	defer logging() //akan di panggil ketika sebuabh fungsi selesai di eksekusi
	println("Application running")
}

func main() {
	runApplication()
}
