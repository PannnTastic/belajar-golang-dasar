package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {

	var address *Address = new(Address)
	var address1 *Address = address
	address1.Province = "SulSel"
	fmt.Println(address1)
	fmt.Println(address)
}
