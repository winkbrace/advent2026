package main

import (
	"fmt"
	"log"
	"os"

	"github.com/winkbrace/advent2026/day01"
	inputReader "github.com/winkbrace/advent2026/input"
)

func main() {
	puzzle := os.Args[1]
	filename := "input.txt"
	if len(os.Args) > 2 && os.Args[2] == "example" {
		filename = "example.txt"
	}

	input, err := inputReader.Read(puzzle, filename)
	if err != nil {
		log.Fatalln(err)
	}

	functions := map[string]func(string) (int, error){
		"1a": day01.A,
		"1b": day01.B,
	}
	result, err := functions[puzzle](input)
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println(result)
}
