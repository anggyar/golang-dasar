package main

import "fmt"

func sumAll(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}

	return total
}
func main() {
	total := sumAll(10, 10, 10, 10) // 40
	fmt.Println(total)              //harusnya 40

	numbers := []int{10, 10, 10, 10} //slice isi 40
	fmt.Println(sumAll(numbers...))  //slice akan di konversi menjadi kembalian function sumAll
}
