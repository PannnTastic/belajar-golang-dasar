package main

import "fmt"

// kita bisa membuat function dengan parameter nya menjadi sebuah alias
type bl func(string) bool

// func bisa d buat sebagai parameter
func regist(name string, blacklist bl) {
	if blacklist(name) {
		fmt.Println("You are blocked", name)
	} else {
		fmt.Println("Welcome", name)
	}
}
func main() {
	black := func(name string) bool {
		return name == "anjing"
	}
	regist("eko", black)
	regist("anjing", black)

	//bisa buat langsung func tanpa nama atau d sebut anonymous func
	regist("anjing", func(name string) bool {
		return name == "anjing"
	})
}
