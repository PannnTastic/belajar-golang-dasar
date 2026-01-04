package main

import (
	"errors"
	"fmt"
)

func pembagian(nilai int, pembagi int) (int, error) {
	if pembagi == 0 {
		return 0, errors.New("\npembagi tidak boleh kurang dari 1")
	} else {
		return nilai / pembagi, nil
	}
}
func main() {
	hasil, err := pembagian(100, 0)
	if err == nil {
		fmt.Println(hasil)
	} else {
		fmt.Println(err)
	}
}
