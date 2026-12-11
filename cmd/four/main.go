package main

import (
	"os"
	"log"
	"bufio"
	"fmt"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	file, err := os.Open("inputs/04-input.txt")
	if err != nil {
		log.Fatal("Could not open input file!")
	}
	defer file.Close()

	var barcodes []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		code := scanner.Text()
		barcodes = append(barcodes, code)
	}

	switch os.Args[1] {
	case "one":
		instructions := one(barcodes)
		fmt.Println("Minimal Number of Instructions: ", instructions)	
	}
}

func one(barcodes[] string ) int {
	instructions := 0

	return instructions
}
