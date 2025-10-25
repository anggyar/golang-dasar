package main

import "fmt";

func main() {
	type NoKTP string;


	var noKTP1 NoKTP = "12345678910001"

	var contoh string = "2222222222222"
	var contohKTP NoKTP = NoKTP(contoh);

	fmt.Println(noKTP1);
	fmt.Println(contoh);
	fmt.Println(contohKTP);
}