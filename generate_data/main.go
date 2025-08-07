package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	size := 100000 // Size of the dataset
	dataset := make([]int, size)
	for i := 0; i < size; i++ {
		dataset[i] = rand.Intn(1000000) // Random integers between 0 and 999999
	}

	// Convert integers to strings
	strNumbers := make([]string, len(dataset))
	for i, num := range dataset {
		strNumbers[i] = strconv.Itoa(num)
	}

	// Join with spaces and write to file
	output := strings.Join(strNumbers, " ")
	err := os.WriteFile("data.txt", []byte(output), 0644)
	if err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		return
	}
}
