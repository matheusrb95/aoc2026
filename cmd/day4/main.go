package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const input string = "./cmd/day4/input.txt"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	file, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	var totalPart1 int
	var barcodePart2 string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		barcode := scanner.Text()
		totalPart1 += checkLetterMatch(barcode, 1)
		barcodePart2 += barcode
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner err: %w", err)
	}

	fmt.Println(totalPart1)
	fmt.Println(checkLetterMatch(barcodePart2, 1))

	return nil
}

func checkLetterMatch(barcode string, number int) int {
	for i := range number {
		seq := arrangeSequence(barcode, i, number)
		if !checkSequence(seq) {
			return checkLetterMatch(barcode, number+1)
		}
	}

	return number
}

func arrangeSequence(barcode string, starting, number int) string {
	var result []byte
	for i := starting; i < len(barcode); i += number {
		result = append(result, barcode[i])
	}

	return string(result)
}

func checkSequence(seq string) bool {
	for i := 0; i < len(seq); i++ {
		if seq[i] == '?' {
			continue
		}

		for j := i; j < len(seq); j++ {
			if seq[j] == '?' {
				continue
			}

			if seq[i] != seq[j] {
				return false
			}
		}
	}

	return true
}

// 1-
// 0 o
// 1 ?
// 2 ?
// 3 v
// 4 ?
// 5 ?
// 6 ?
// 7 y

// 2-
// 0 o	1 ?
// 2 ?	3 v
// 4 ?	5 ?
// 6 ?	7 y

// 3-
// 0 o	1 ?	2 ?	4 ?
// 3 v	4 ?	5 ?	7 y
// 6 ?

// 4-
// 0 o	1 ?	2 ?	3 v
// 4 ?	5 ?	6 ?	7 y

// 5-
// 0 o	1 ?	2 ?	3 v	4 ?
// 5 ?	6 ?	7 y
