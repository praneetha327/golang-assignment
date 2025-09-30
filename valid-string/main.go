package main

import (
	"fmt"
)

type Stack []string

func (s *Stack) Push(val string) {
	*s = append(*s, val)
}

func (s *Stack) Pop() (string, bool) {
	if len(*s) == 0 {
		return "", false
	}
	index := len(*s) - 1
	element := (*s)[index]
	*s = (*s)[:index]
	return element, true
}

func isValid(s string, l int) bool {
	var st Stack
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	for i := 0; i < l; i++ {
		if s[i] == '{' || s[i] == '(' || s[i] == '[' {
			st.Push(string(s[i]))
		} else {
			popped_element, err := st.Pop()
			if !err || popped_element != string(pairs[rune(s[i])]) {
				return false
			}
		}
	}
	return len(st) == 0
}

func main() {

	var input_string string
	fmt.Print("Enter input string: ")
	fmt.Scan(&input_string)
	fmt.Print("Input string: ", input_string, "\n")
	length := len(input_string)
	if isValid(input_string, length) {
		fmt.Print("The string is valid")
	} else {
		fmt.Print("The string is not valid")
	}
}
