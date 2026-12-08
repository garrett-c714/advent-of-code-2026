
package main

import (
	"bufio"
	"log"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	file, err := os.Open("inputs/02-input.txt")
	if err != nil {
		log.Fatal("Could not open input file!")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	switch os.Args[1] {
	case "one":
		one(scanner)
	}
}

func one(scanner *bufio.Scanner) {
	scanner.Scan()
	program := scanner.Text()

	//log.Printf("Program: %s\n", program)

	path := "roygbv"
	path = path + path

	distance := 0
	curLocation := "r"

	for i := range len(program) {
		nextSeek := program[i]

		curIdx := strings.Index(path, curLocation)
		seekIdx := strings.IndexByte(path[curIdx + 1:], nextSeek)

		seekIdx += curIdx + 1

		distance += (seekIdx - curIdx)

		curLocation = string(nextSeek)
	}

	log.Printf("Total distance traveled: %d\n", distance)
}
