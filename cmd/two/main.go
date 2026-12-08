
package main

import (
	"bufio"
	"log"
	"os"
	"strings"
	"slices"
	"cmp"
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
	scanner.Scan()
	program := scanner.Text()

	switch os.Args[1] {
	case "one":
		dist := one(program)
		log.Printf("Total distance traveled: %d\n", dist)
	case "two":
		dist := two(program)
		log.Printf("Distance traveled on new program: %d\n", dist)
	}
}

func one(program string) int {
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

	return distance
}

func two(program string) int {
	path := "roygbv"
	hierarchy := path[1:] + string(path[0])

	programSlice := []byte(program)

	slices.SortFunc(programSlice, func(a, b byte) int {
		return cmp.Compare(strings.IndexByte(hierarchy, b), strings.IndexByte(hierarchy, a))
	})

	log.Printf("Reordered Program: %s\n", programSlice)
	return one(string(programSlice))
}
