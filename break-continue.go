package main

func main() {
	for i := 0; i < 10; i++ {
		if i == 5 {
			break
		}

		println("Perulangan ke", i)
	}

	println("======================")
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}

		println("Perulangan ke", i)
	}
}
