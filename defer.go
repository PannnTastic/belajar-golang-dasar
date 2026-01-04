package main

import "fmt"

func log() {
	fmt.Println("log")
}

func run() {
	defer log()
	fmt.Println("run application")
}

func main() {
	run()
}
