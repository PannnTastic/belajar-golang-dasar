package main

import "fmt"

func endApp() {
	fmt.Println("End App")
}
func runApp(error bool) {
	defer endApp()

	if error {
		panic("error")
	}
}

func main() {
	runApp(true)
}
