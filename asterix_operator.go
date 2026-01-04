package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	address := Address{"Makassar", "Sulawesi Selatan", "Indonesia"}

	address1 := &address
	address1.City = "Tulungagung"
	fmt.Println(address)
	fmt.Println(address1)

	*address1 = Address{"Jakarta", "DKI Jakarta", "Indonesia"}
	fmt.Println(address)
	fmt.Println(address1)
}
