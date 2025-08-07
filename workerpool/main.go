package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"runtime"
	"time"
)

// Global worker pool - semaphore to limit concurrent goroutines
var workerPool chan struct{}

func init() {
	// Initialize with number of CPU cores
	workerPool = make(chan struct{}, runtime.NumCPU())
}

func quickSortWithPool(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	// Use sequential for small arrays to avoid overhead
	if len(arr) < 1000 {
		return quickSortSequential(arr)
	}

	// Partition the array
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

	// Channels to receive results
	leftCh := make(chan []int, 1)
	rightCh := make(chan []int, 1)

	// Try to get a worker for left partition
	select {
	case workerPool <- struct{}{}: // Got worker slot
		go func() {
			defer func() { <-workerPool }() // Release slot when done
			leftCh <- quickSortWithPool(left)
		}()
	default: // No workers available - use sequential
		leftCh <- quickSortSequential(left)
	}

	// Try to get a worker for right partition
	select {
	case workerPool <- struct{}{}: // Got worker slot
		go func() {
			defer func() { <-workerPool }() // Release slot when done
			rightCh <- quickSortWithPool(right)
		}()
	default: // No workers available - use sequential
		rightCh <- quickSortSequential(right)
	}

	// Wait for both results
	sortedLeft := <-leftCh
	sortedRight := <-rightCh

	// Combine results
	return append(append(sortedLeft, pivot), sortedRight...)
}

// Sequential fallback implementation
func quickSortSequential(arr []int) []int {
	if len(arr) <= 1 {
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

	left = quickSortSequential(left)
	right = quickSortSequential(right)

	return append(append(left, pivot), right...)
}

func main() {
	data, err := readDataFromFile("data.txt") // Read data from data.txt file
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	start := time.Now()                   // Start the timer
	sortedData := quickSortWithPool(data) // Sort the dataset using quicksort
	elapsed := time.Since(start)          // Measure the elapsed time

	fmt.Println("Sorted Data:", sortedData[:10], "...", sortedData[len(sortedData)-10:]) // Print the first 10 and last 10 sorted elements for verification
	fmt.Printf("Elapsed time: %v\n", elapsed)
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
