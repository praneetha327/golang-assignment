package main

import (
	"fmt"
)

func main() {
	var str1 string
	fmt.Print("enter the string: ")
	fmt.Scan(&str1)
	res := ""
	for i := 0; i < len(str1); i++ {
		for j := i + 1; j < len(str1); j++ {
			substr := str1[i : j+1]
			if isPalindrome(substr) {
				if len(substr) > len(res) {
					res = substr
				}
			}
		}
	}
	fmt.Print(res)
}

func isPalindrome(substr string) bool {
	l := len(substr)
	for i := 0; i < l/2; i++ {
		if substr[i] != substr[l-1-i] {
			return false
		}
	}
	return true
}
