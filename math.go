package main

import "fmt"

func main() {
	a := 10
	b := 20
	d := 5
	c := a + b - d

	i := 10
	fmt.Println("nilai awal i = ", i)

	i += 10
	fmt.Println("i + 10 = ", i)

	i -= 2
	fmt.Println("i - 2 = ", i)

	fmt.Println("nilai c = ", c)
	fmt.Println("nilai d = ", d)

	j := 1
	fmt.Println("nilai awal j = ", j)
	j++
	fmt.Println("nilai j + 1 = ", j)
	j++

	fmt.Println("nilai j + 1 = ", j)
}
