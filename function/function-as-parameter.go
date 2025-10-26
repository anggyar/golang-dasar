package main

type Filter func(string) string

func sayHelloFiltered(name string, filter Filter) {
	filteredName := filter(name)
	println("Filtered:" + filteredName)
}

func spamFilter(name string) string {
	if name == "Anjing" {
		return "kasar cuk"
	} else {
		return name
	}
}

func main() {
	filter := spamFilter
	sayHelloFiltered("Anggyar", spamFilter)
	sayHelloFiltered("Anjing", filter)
}
