package main

import (
	"fmt"
)

func main() {
	var length int
	fmt.Print("enter length: ")
	fmt.Scan(&length)
	a := 0
	b := 1
	if length < 3 {
		fmt.Print(a, b)
	} else {
		fmt.Print(a, ",", b)
		for i := 0; i < length-2; i++ {
			z := a + b
			fmt.Print(",", z)
			a = b
			b = z
		}
	}
}
