package main

import "fmt"

type Person struct {
	name string
	age  int
}

// struct method
func (p Person) sayHello() {
	fmt.Println("Hello,", p.name)
}
func main() {
	eko := Person{"Eko", 20}
	//var eko Person
	//eko.name = "Eko"
	//eko.age = 25
	fmt.Println("eko", eko)

	//memanggil struct method
	agas := Person{"Agas", 20}
	agas.sayHello()
}
