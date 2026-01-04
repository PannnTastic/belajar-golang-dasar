package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func changeCountry(address *Address) {
	address.City = "Tulungagung"
	address.Province = "Jatim"
}

func main() {
	address := Address{"Makassar", "Sulsel", "Indonesia"}
	fmt.Println("ini ga make pointer function", address)
	changeCountry(&address)
	fmt.Println("ini udah d ubah make function pointer", address)
}
