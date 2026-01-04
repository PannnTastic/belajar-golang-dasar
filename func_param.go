package main

import "fmt"

type str func(string) string

func sayHellowithfilter(name string, filter str) {
	filtered := filter(name)
	fmt.Println("Halo " + filtered)

}

func filter(name string) string {
	if name == "Anjing" {
		return "..."
	} else {
		return name
	}
}

func main() {
	sayHellowithfilter("Agas", filter)
	filtered := filter
	sayHellowithfilter("Anjing", filtered)
}
