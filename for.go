package main

func main() {
	names := []string{"Anggyar", "Muhamad", "Yahya"}
	kota := []string{"Jakarta", "Bandung", "Surabaya"}

	for i := 0; i < len(names); i++ {
		println("Hello " + names[i])
	}

	// ini kalau mau akses key index
	for index, namaKota := range kota {
		println("index", index, "=", namaKota)
	}

	// ini kalau gak mau akses key index
	for _, namaKota := range kota {
		println(namaKota)
	}

}
