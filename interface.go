package main

import "fmt"

type Person1 struct {
	Name string
}
type HasName interface {
	GetName() string
}

func (person1 Person1) GetName() string {
	return person1.Name
}

func SayHello(value HasName) {
	fmt.Println("Halo", value.GetName())
}

type Animal struct {
	name string
}

func (animal Animal) GetName() string {
	return animal.name
}

func main() {
	person := Person1{Name: "John"}
	SayHello(person)
	tiger := Animal{name: "Tiger"}
	SayHello(tiger)
}
