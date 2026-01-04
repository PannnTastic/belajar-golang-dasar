package main

import "fmt"

func getGoodbye(name string) string {
	return "Goodbye"
}
func main() {

	//gfunction as value
	goodbye := getGoodbye
	fmt.Println(goodbye("agas"))
}
