package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const gradeCount = 5

// parseGrades converts a line of text into exactly gradeCount grades,
// returning an error if the count is wrong or any value is invalid.
func parseGrades(line string) ([]float64, error) {
	fields := strings.Fields(line)
	if len(fields) != gradeCount {
		return nil, fmt.Errorf("expected %d grades, got %d", gradeCount, len(fields))
	}

	grades := make([]float64, 0, gradeCount)
	for _, field := range fields {
		value, err := strconv.ParseFloat(field, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a number", field)
		}
		if math.IsNaN(value) || value < 0 || value > 100 {
			return nil, fmt.Errorf("%s is out of range (must be 0-100)", field)
		}
		grades = append(grades, value)
	}
	return grades, nil
}

// readGrades prompts the user until a valid line of grades is entered.
// It returns an error if input ends before valid grades are provided.
func readGrades(reader *bufio.Reader) ([]float64, error) {
	fmt.Println("Enter five grades (0-100):")
	for {
		line, err := reader.ReadString('\n')
		if strings.TrimSpace(line) == "" && err != nil {
			return nil, errors.New("no input received")
		}

		grades, parseErr := parseGrades(line)
		if parseErr == nil {
			return grades, nil
		}
		fmt.Printf("Invalid input: %v. Please try again:\n", parseErr)

		if err != nil {
			return nil, errors.New("input ended before valid grades were entered")
		}
	}
}

// calculateAverage returns the mean of the grades.
func calculateAverage(grades []float64) float64 {
	total := 0.0
	for _, grade := range grades {
		total += grade
	}
	return total / float64(len(grades))
}

// findHighest returns the largest grade in the slice.
func findHighest(grades []float64) float64 {
	highest := grades[0]
	for _, grade := range grades[1:] {
		if grade > highest {
			highest = grade
		}
	}
	return highest
}

// findLowest returns the smallest grade in the slice.
func findLowest(grades []float64) float64 {
	lowest := grades[0]
	for _, grade := range grades[1:] {
		if grade < lowest {
			lowest = grade
		}
	}
	return lowest
}

// letterGrade maps an average to a letter grade.
func letterGrade(average float64) string {
	switch {
	case average >= 90:
		return "A"
	case average >= 80:
		return "B"
	case average >= 70:
		return "C"
	case average >= 60:
		return "D"
	default:
		return "F"
	}
}

// printReport displays the formatted summary report.
func printReport(grades []float64) {
	average := calculateAverage(grades)
	fmt.Println()
	fmt.Println("Student Grade Report")
	fmt.Printf("Average: %.2f\n", average)
	fmt.Printf("Highest: %s\n", strconv.FormatFloat(findHighest(grades), 'f', -1, 64))
	fmt.Printf("Lowest: %s\n", strconv.FormatFloat(findLowest(grades), 'f', -1, 64))
	fmt.Printf("Letter Grade: %s\n", letterGrade(average))
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	grades, err := readGrades(reader)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	printReport(grades)
}
