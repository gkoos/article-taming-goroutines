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
	sortedData := quickSort(data) // Sort the dataset using quicksort
	elapsed := time.Since(start)  // Measure the elapsed time

	fmt.Println("Sorted Data:", sortedData[:10], "...", sortedData[len(sortedData)-10:]) // Print the first 10 and last 10 sorted elements for verification
	fmt.Printf("Elapsed time: %v\n", elapsed)
}

func quickSort(arr []int) []int {
	// Halt condition: if the array has less than 0 or 1 element, it's sorted
	if len(arr) == 1 || len(arr) == 0 {
		return arr
	}

	// Divide the array into two partitions
	// Everything less than the pivot goes to the left, everything greater (or equal) goes to the right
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

	// Recursively sort the partitions
	left = quickSort(left)
	right = quickSort(right)

	// Combine the left array, the pivot element, and the right array
	// Here both left and right are already sorted because of the recursive calls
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
