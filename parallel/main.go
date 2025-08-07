package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	data, err := readDataFromFile("data.txt") // Read data from data.txt file
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	start := time.Now()           // Start the timer
	sortedData := quickSortParallel(data) // Sort the dataset using quicksort
	elapsed := time.Since(start)  // Measure the elapsed time

	fmt.Println("Sorted Data:", sortedData[:10], "...", sortedData[len(sortedData)-10:]) // Print the first 10 and last 10 sorted elements for verification
	fmt.Printf("Elapsed time: %v\n", elapsed)
}

func quickSortParallel(arr []int) []int {
    if len(arr) == 1 || len(arr) == 0 {
        return arr
    }

    pivot := arr[len(arr)/2]
    left := []int{}
    right := []int{}
    for _, v := range arr {
        if v < pivot {
            left = append(left, v)
        } else if v > pivot {
            right = append(right, v)
        }
    }

    // Create channels to receive the sorted partitions
    leftCh := make(chan []int)
    rightCh := make(chan []int)

    // Sort the left and right partitions in goroutines
    go func() {
        leftCh <- quickSortParallel(left)
    }()

    go func() {
        rightCh <- quickSortParallel(right)
    }()

    // Wait for both goroutines to finish and collect the results
    left = <-leftCh
    right = <-rightCh

    return append(append(left, pivot), right...)
}

// readDataFromFile reads space-separated integers from a text file
func readDataFromFile(filename string) ([]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	numbers := strings.Fields(string(content))
	data := make([]int, len(numbers))

	for i, numStr := range numbers {
		num, err := strconv.Atoi(numStr)
		if err != nil {
			return nil, fmt.Errorf("invalid number '%s': %v", numStr, err)
		}
		data[i] = num
	}

	return data, nil
}
