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

	var forest []string
	for scanner.Scan() {
		row := scanner.Text()
		forest = append(forest, row)
	}

	switch os.Args[1] {
	case "one":
		squares := one(forest)
		fmt.Println("Number of Squares: ", squares)

	case "two":
		squares := one(forest)
		rotatedSquares := two(forest)
		fmt.Println("Number of Regular Squares: ", squares)
		fmt.Println("Number of Rotated Squares: ", rotatedSquares)
		fmt.Println("Total Number of Squares: ", squares + rotatedSquares)
	}
}

func inForest(forest []string, row int, col int) bool {
	width := len(forest[0])
	height := len(forest)

	boundedX := col >= 0 && col < width
	boundedY := row >= 0 && row < height

	return boundedX && boundedY
}

func one(forest []string) int {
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

func two(forest []string) int {
	squares := 0

	for i := range len(forest) - 1 {

		// Get indices of trees in row
		var treeIdxs []int
		for j := range len(forest[i]) {
			if forest[i][j] == '#' {
				treeIdxs = append(treeIdxs, j)
			}
		}

		for _, idx := range treeIdxs {
			//log.Printf("Starting tree @ [%d, %d]\n", i, idx)
			j := idx + 1
			for j < len(forest[i]) {
				k := i + 1
				for k < len(forest) {

					rightCorner := forest[k][j] == '#'
					if !rightCorner {
						k++
						continue
					}

					//log.Printf("Found right corner @ [%d, %d]\n", j, k)

					horzDiff := j - idx
					vertDiff := k - i

					yCheck := idx - vertDiff
					xCheck := i + horzDiff

					if inForest(forest, xCheck, yCheck) {
						if forest[xCheck][yCheck] == '#' {
							yCheck2 := j - vertDiff
							xCheck2 := k + horzDiff

							if inForest(forest, xCheck2, yCheck2) {
								if forest[xCheck2][yCheck2] == '#' {
									squares++
								}
							}
						}
					}

					k++
				}

				j++
			}
		}

	}

	return squares
}
