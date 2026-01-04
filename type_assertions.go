package main

import "fmt"

func random() any {
	return 1
}
func main() {
	random := random()
	//randomstring := random.(string)
	//fmt.Println(randomstring)
	//randomint := random.(int)
	//fmt.Println(randomint)
	switch value := random.(type) {
	case string:
		fmt.Println("string", value)
	case int:
		fmt.Println("int", value)
	default:
		fmt.Println("Unknown", value)
	}
}
