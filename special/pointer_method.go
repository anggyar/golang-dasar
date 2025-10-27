package main

import "fmt"

type Man struct {
	Name string
}

func (man *Man) Married() {
	man.Name = "Mr. " + man.Name
}
func main() {
	Anggyar := Man{"Anggyar"}

	Anggyar.Married()

	fmt.Println(Anggyar.Name)

}
