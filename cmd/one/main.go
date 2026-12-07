package main

import (
	"bufio"
	"log"
	"os"
	"slices"
	"cmp"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	file, err := os.Open("inputs/01-input.txt")
	if err != nil {
		log.Fatal("Could not open input file!")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	switch os.Args[1] {
	case "one":
		one(scanner)
	case "two":
		two(scanner)
	}
}

type Entry struct {
	IdNum 	string
	Count	int
}

func one(scanner *bufio.Scanner) {
	occurrences := make(map[string]int)

	for scanner.Scan() {
		idNum := scanner.Text()

		//log.Printf("IdNum: %s\n", idNum)

		if _, ok := occurrences[idNum]; ok {
			occurrences[idNum] += 1
		} else {
			occurrences[idNum] = 1
		}
	}

	countsSlice := make([]Entry, 0, len(occurrences))

	for num, count := range occurrences {
		countsSlice = append(countsSlice, Entry{IdNum: num, Count: count})
	}

	slices.SortFunc(countsSlice, func(a, b Entry) int {
		return cmp.Compare(b.Count, a.Count)
	})

	answer := 1
	for i := range 3 {
		IdNumNum, _ := strconv.Atoi(countsSlice[i].IdNum)
		answer *= IdNumNum
	}

	log.Printf("Answer: %d\n", answer)

}

func two(scanner *bufio.Scanner) {
	occurrences := make(map[string]int)

	for scanner.Scan() {
		idNum := scanner.Text()

		//log.Printf("IdNum: %s\n", idNum)

		if _, ok := occurrences[idNum]; ok {
			occurrences[idNum] += 1
		} else {
			occurrences[idNum] = 1
		}
	}

	countsSlice := make([]Entry, 0, len(occurrences))

	for num, count := range occurrences {
		countsSlice = append(countsSlice, Entry{IdNum: num, Count: count})
	}

	slices.SortFunc(countsSlice, func(a, b Entry) int {
		return cmp.Compare(b.Count, a.Count)
	})

	answer := 1
	for i := range 3 {
		IdNumNum, _ := strconv.Atoi(countsSlice[len(countsSlice) - (i+1)].IdNum)
		answer *= IdNumNum
	}

	log.Printf("Answer: %d\n", answer)

}

