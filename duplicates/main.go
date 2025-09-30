package main

import (
	"fmt"
)

func main() {
	var input_array []int
	var sub_array []int
	var val, count int
	fmt.Print("Enter size of array: ")
	fmt.Scan(&count)
	fmt.Print("Enter the array elements: ")
	for i := 0; i < count; i++ {
		fmt.Scan(&val)
		input_array = append(input_array, val)
	}

	for i := 0; i < count; i++ {

		flag := 0
		for j := 0; j < len(sub_array); j++ {
			if input_array[i] == sub_array[j] {
				flag = 1
				break
			}

		}
		if flag == 0 {
			sub_array = append(sub_array, input_array[i])
		}
	}

	fmt.Print(sub_array)
}
