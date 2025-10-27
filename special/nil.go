package main

func NewMap(name string) map[string]string {
	if name == "" {
		return nil
	} else {
		return map[string]string{
			"name": name,
		}
	}
}
func main() {
	data := NewMap("")

	if data == nil {
		println("Data is nil")
	} else {
		println(data["name"])
	}
}
