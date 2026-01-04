package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	//address := Address{"Makassar", "Sulawesi Selatan", "Indonesia"}
	//fmt.Println(address)
	//address1 := address
	//address1.City = "Tulungagung"
	//address1.Province = "Jawa Timur"
	//fmt.Println(address1)
	address := Address{"Makassar", "Sulawesi Selatan", "Indonesia"}

	address1 := &address
	address1.City = "Tulungagung"
	fmt.Println(address)
	fmt.Println(address1)
}
