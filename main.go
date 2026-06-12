package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . data.txt")
		return
	}

	numbers, err := readNumbers(os.Args[1])
	if err != nil {
		fmt.Println("Error", err)
		return
	}

	fmt.Printf("Average: %d\n", int(math.Round(average(numbers))))
	fmt.Printf("Median: %d\n", int(math.Round(median(numbers))))
	fmt.Printf("Variance: %d\n", int(math.Round(variance(numbers))))
	fmt.Printf("Standard Deviation: %d\n", int(math.Round(standardDeviation(numbers))))

}

func readNumbers(path string) ([]int, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	text := strings.TrimSpace(string(content))

	if text == "" {
		return nil, fmt.Errorf("empty file")
	}
	
	lines := strings.Split(text, "\n")

	var numbers []int

	for _, line := range lines {
		line = strings.TrimSpace(line)

		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}

func average(numbers []int) float64 {
	// used 64 bits in order to keep precision
	sum := 0

	for _, number := range numbers {
		sum += number
	}
	return float64(sum) / float64(len(numbers))
}

func median(numbers []int) float64 {
	sorted := make([]int, len(numbers)) 
	copy(sorted, numbers) // no queremos modificar el slice original

	sort.Ints(sorted)

	mid := len(sorted) / 2

	if len(sorted)%2 != 0 {
		return float64(sorted[mid])
	}
	return float64(sorted[mid-1]+sorted[mid]) / 2
}

func variance(numbers []int) float64 {
	avg := average(numbers)
	// Measures how spread out the values are around the average.

	var sum float64

	for _, number := range numbers {
		diff := float64(number) - avg
		sum += diff * diff
		// Square the distance so negative and positive values don't cancel out. (keep all distances positive)
	}
	return  sum / float64(len(numbers))
}

func standardDeviation(numbers []int) float64 {
	return math.Sqrt(variance(numbers))
}