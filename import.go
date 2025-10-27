package main

import (
	"fmt"
	"golang-dasar/helper"
)

func main() {
	result := helper.SayHello("Geng solo")
	fmt.Println("Hello Geng")
	fmt.Println(result)

	fmt.Println("Ini adalah aplikasi " + helper.Application)
}
