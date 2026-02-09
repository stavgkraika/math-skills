package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"

	"math-skills/internal"
)

func main() {
	// Ensure file argument exists
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run program.go data.txt")
		return
	}

	filePath := os.Args[1]

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var numbers []float64

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// Convert each line to number
		value, err := strconv.ParseFloat(line, 64)
		if err != nil {
			fmt.Println("Invalid number in file:", line)
			return
		}
		numbers = append(numbers, value)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	if len(numbers) == 0 {
		fmt.Println("File contains no data")
		return
	}

	avg := internal.Average(numbers)
	med := internal.Median(numbers)
	varianceVal := internal.Variance(numbers, avg)
	stdDev := math.Sqrt(varianceVal)

	fmt.Println("Average:", int(math.Round(avg)))
	fmt.Println("Median:", int(math.Round(med)))
	fmt.Println("Variance:", int(math.Round(varianceVal)))
	fmt.Println("Standard Deviation:", int(math.Round(stdDev)))
}


