package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func smallestString(arr []string) string {
	if len(arr) < 2 {
		return ""
	}
	bestI, bestJ := 0, 1
	bestSum := len(arr[0]) + len(arr[1])

	for i := 0; i < len(arr)-1; i++ {
		for j := i + 1; j < len(arr); j++ {
			sum := len(arr[i]) + len(arr[j])
			if sum < bestSum || (sum == bestSum && (i < bestI || (i == bestI && j < bestJ))) {
				bestSum, bestI, bestJ = sum, i, j
			}
		}
	}
	return arr[bestI] + arr[bestJ]
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter the strings seperated by commas: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	strings := strings.Split(input, ",")
	// fmt.Print(strings)
	result := smallestString(strings)
	fmt.Print(result)
}
