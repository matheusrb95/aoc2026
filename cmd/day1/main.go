package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type IDCount struct {
	ID    int
	Count int
}

func run() error {
	file, err := os.Open("cmd/day1/input.txt")
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	idCounter := make(map[int]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		number, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return fmt.Errorf("string to int: %w", err)
		}

		idCounter[number]++
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner err: %w", err)
	}

	mostCommons := threeMostCommon(idCounter)
	fmt.Printf("the most common ids are: %d, %d and %d\nmultiplication is: %d\n", mostCommons[0].ID, mostCommons[1].ID, mostCommons[2].ID, mostCommons[0].ID*mostCommons[1].ID*mostCommons[2].ID)

	leastCommons := threeLeastCommon(idCounter)
	fmt.Printf("the least common ids are: %d, %d and %d\nmultiplication is: %d\n", leastCommons[0].ID, leastCommons[1].ID, leastCommons[2].ID, leastCommons[0].ID*leastCommons[1].ID*leastCommons[2].ID)

	return nil
}

func threeMostCommon(counter map[int]int) [3]IDCount {
	var result [3]IDCount

	for id, count := range counter {
		if result[0].ID == 0 || result[0].Count <= count {
			result[1] = result[0]

			result[0] = IDCount{ID: id, Count: count}

			continue
		}

		if result[1].ID == 0 || result[1].Count <= count {
			result[2] = result[1]

			result[1] = IDCount{ID: id, Count: count}

			continue
		}

		if result[2].ID == 0 || result[2].Count <= count {
			result[2] = IDCount{ID: id, Count: count}

			continue
		}
	}

	return result
}

func threeLeastCommon(counter map[int]int) [3]IDCount {
	var result [3]IDCount

	for id, count := range counter {
		if result[0].ID == 0 || result[0].Count >= count {
			result[1] = result[0]

			result[0] = IDCount{ID: id, Count: count}

			continue
		}

		if result[1].ID == 0 || result[1].Count >= count {
			result[2] = result[1]

			result[1] = IDCount{ID: id, Count: count}

			continue
		}

		if result[2].ID == 0 || result[2].Count >= count {
			result[2] = IDCount{ID: id, Count: count}

			continue
		}
	}

	return result
}
