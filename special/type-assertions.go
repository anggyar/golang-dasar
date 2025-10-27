package main

func random() any {
	return true
}

func main() {
	var data any = random()

	// // type assertion
	// var valueString string = data.(string)

	// fmt.Println(valueString)

	// var valueInt int = data.(int)

	// fmt.Println(valueInt)

	switch value := data.(type) {
	case string:
		println("String", value)
	case int:
		println("Int", value)
	case bool:
		println("Bool", value)
	default:
		println("Unknown Type")
	}

}
