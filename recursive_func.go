package main

import "fmt"

func factorialLoop(num int) int {
	result := 1
	for i := num; i > 0; i-- {
		result *= i
	}

	return result
}
func factorialRecursive(value int) int {
	if value == 1 {
		return 1
	} else {
		return value * factorialLoop(value-1)
	}
}
func main() {
	res := factorialLoop(2)
	fmt.Println(res)
	rec := factorialRecursive(4)
	fmt.Println(rec)
}
