package main

import "fmt"

func endAppl() {
	fmt.Println("endApp")
	msg := recover()
	fmt.Println(msg)
}

// penggunaan recover yang salah
func runAppl(error bool) {
	defer endAppl()
	if error {
		panic("UPS ERROR")
	}
	//pindahkan recover ke defer function
	//msg := recover()
	//fmt.Println(msg)
}

func main() {
	runAppl(true)
}
