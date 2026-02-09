# Math Skills

A Go program that calculates statistical measures from a dataset.

## Features

- Average (Mean)
- Median
- Variance
- Standard Deviation

## Usage

```bash
go run cmd/main.go data.txt
```

## Input Format

The input file should contain one number per line:

```
189
113
121
114
145
110
```

## Output

```
Average: 132
Median: 118
Variance: 748
Standard Deviation: 27
```

## Testing

Run all tests:

```bash
go test ./...
```

Test specific packages:

```bash
go test ./internal
go test ./cmd
```

## Project Structure

```
math-skills/
├── cmd/
│   ├── main.go
│   └── main_test.go
├── internal/
│   ├── average.go
│   ├── average_test.go
│   ├── median.go
│   ├── median_test.go
│   ├── variance.go
│   └── variance_test.go
├── data.txt
├── go.mod
└── README.md
```
