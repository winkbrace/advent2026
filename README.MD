# Advent of Code 2026

Solve the puzzles using Go language.

## Run

```go
go run . 1a
```

## Go stuff

### Organization
- This project is a module.
- Each day is a package. Object and variable visibility lives on package level. 
- Shared packages must be imported, and only public methods/properties can be used.

### Language specifics
- Starting with UpperCase = public, lowerCase = private

### Error handling
- methods return a second `error` argument, so errors can be tested and handled centrally.
- "%w" wraps the original error with fmt.Errorf