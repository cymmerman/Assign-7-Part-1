# Student Grade Analyzer

A command-line Go program that reads five grades (0-100), validates them, and prints a summary report with the average, highest, lowest, and letter grade.

## Requirements

- Go 1.21 or newer

## Run

```
go run .
```

Or build and run:

```
go build -o grade-analyzer
./grade-analyzer
```

Enter the five grades on one line, separated by spaces:

```
Enter five grades (0-100):
85 92 78 96 89

Student Grade Report
Average: 88.00
Highest: 96
Lowest: 78
Letter Grade: B
```

## Input validation

If the line has the wrong number of grades, contains a non-numeric value, or contains a grade below 0 or above 100, the program prints a clear message and asks again. If input ends before valid grades are entered, it prints an error and exits with code 1.

## Letter grades

| Average | Letter |
|---------|--------|
| 90 and up | A |
| 80 - 89.99 | B |
| 70 - 79.99 | C |
| 60 - 69.99 | D |
| Below 60 | F |

## Testing

`test_output.txt` has the output of each test run: the sample input, five zeros, five hundreds, averages exactly on the A and B boundaries, a negative grade, a grade above 100, non-numeric input, and a wrong number of grades. To repeat one:

```
printf "85 92 78 96 89\n" | go run .
```

## Files

- `main.go` - program source
- `go.mod` - module definition (no external dependencies, so no go.sum)
