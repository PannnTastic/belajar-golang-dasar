package main

import "fmt"

func main() {
	fmt.Println("Hello World")

	//const (
	//	firstName = "Ahmad"
	//	lastName  = "Irfan"
	//)
	//fmt.Println(firstName, lastName)
	//name := "Pannn"
	//e := name[0]
	//estring := string(e)
	//fmt.Println(estring)
	//var names [3]string
	//names[0] = "Gopher"
	//fmt.Println(names[0])

	//names := [3]string{
	//	"John",
	//	"Paul",
	//	"George",
	//}
	//fmt.Println(names)

	values := [...]int{
		1, 2, 3, 4,
	}
	fmt.Println(values)
	fmt.Println(len(values))
	values[3] = 100
	fmt.Println(values)
}
