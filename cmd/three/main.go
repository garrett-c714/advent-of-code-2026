package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	file, err := os.Open("inputs/03-input.txt")
	if err != nil {
		log.Fatal("Could not open input file!")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	switch os.Args[1] {
	case "one":
		squares := one(scanner)
		fmt.Println("Number of Squares: ", squares)

	case "two":
		//one(scanner)
		file.Seek(0, 0)

		twoScanner := bufio.NewScanner(file)
		rotatedSquares := two(twoScanner)
		fmt.Println("Number of Rotated Squares: ", rotatedSquares)
	}
}

func one(scanner *bufio.Scanner) int {
	var forest []string

	for scanner.Scan() {
		row := scanner.Text()
		forest = append(forest, row)
	}

	squares := 0
	for i := range len(forest) - 1 {
		// Get indices of trees in row
		var treeIdxs []int
		for j := range len(forest[i]) {
			if forest[i][j] == '#' {
				treeIdxs = append(treeIdxs, j)
			}
		}

		//fmt.Println("Tree Indices: ", treeIdxs)

		// Check pairs of indices
		for j := range len(treeIdxs) - 1 {
			k := j + 1
			for k < len(treeIdxs) {
				lTree := treeIdxs[j]
				rTree := treeIdxs[k]

				dist := rTree - lTree

				if (i + dist) >= len(forest) {
					k++
					continue
				}

				if forest[i+dist][lTree] == '#' && forest[i+dist][rTree] == '#' {
					squares++
				}

				k++

			}
		}
	}

	return squares
}

func two(scanner *bufio.Scanner) int {

}
