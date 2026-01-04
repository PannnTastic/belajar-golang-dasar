package main

import "fmt"

type Man struct {
	name string
}

func (m *Man) Married() {
	m.name = "Mr " + m.name
}
func main() {
	person1 := Man{"Agas"}
	person1.Married()
	fmt.Println(person1.name)
}
