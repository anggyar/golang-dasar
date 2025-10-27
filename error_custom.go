package main

import "fmt"

type validationError struct {
	Message string
}

func (v *validationError) Error() string {
	return v.Message
}

type notFoundError struct {
	Message string
}

func (n *notFoundError) Error() string {
	return n.Message
}

func SaveData(id string, data any) error {
	if id == "" {
		return &validationError{Message: "ID tidak boleh kosong"}
	}

	if id != "anggyar" {
		return &notFoundError{Message: "Data tidak ditemukan"}
	}

	// Simulasi penyimpanan data berhasil
	return nil
}

func main() {
	err := SaveData("anggyar", nil)

	if err != nil {
		//!terjadi error
		// if validationErr, ok := err.(*validationError); ok {
		// 	fmt.Println("Validation error:", validationErr.Error())
		// } else if notFoundErr, ok := err.(*notFoundError); ok {
		// 	fmt.Println("Not found Error: ", notFoundErr.Error())
		// } else {
		// 	fmt.Println("Unknown error: ", err.Error())
		// }

		switch FinalError := err.(type) {
		case *validationError:
			fmt.Println("Validation error:", FinalError.Error())
		case *notFoundError:
			fmt.Println("Not found error:", FinalError.Error())
		default:
			fmt.Println("Unknown error:", FinalError.Error())
		}
	} else {
		//sukses
		fmt.Println("Data berhasil disimpan")

	}
}
