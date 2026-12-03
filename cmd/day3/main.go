package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const input string = "cmd/day3/input.txt"

func main() {
	a, err := NewAfforestationFromFile()
	if err != nil {
		log.Fatal(err)
	}

	var total int
	for treePos := range a.Trees {
		for i := range max(a.Height, a.Length) {
			if a.HasEvenlySpacedSquare(treePos, i) {
				total++
			}

			total += a.CountRotatedSquares(treePos, i)
		}
	}

	fmt.Println(total)
}

type Position struct {
	X int
	Y int
}

type Afforestation struct {
	Trees  map[Position]struct{}
	Height int
	Length int
}

func NewAfforestationFromFile() (*Afforestation, error) {
	file, err := os.Open(input)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	trees := make(map[Position]struct{})

	var y, length int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		for x, r := range scanner.Text() {
			if r != '#' {
				continue
			}

			trees[Position{X: x, Y: y}] = struct{}{}
		}

		y++
		length = len(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner err: %w", err)
	}

	result := &Afforestation{
		Trees:  trees,
		Height: y,
		Length: length,
	}

	return result, nil
}

func (a *Afforestation) HasEvenlySpacedSquare(treePos Position, spaces int) bool {
	if spaces == 0 {
		return false
	}

	if treePos.X+spaces >= a.Length {
		return false
	}

	if treePos.Y+spaces >= a.Height {
		return false
	}

	var pos Position

	pos = Position{X: treePos.X + spaces, Y: treePos.Y}
	if _, ok := a.Trees[pos]; !ok {
		return false
	}

	pos = Position{X: treePos.X, Y: treePos.Y + spaces}
	if _, ok := a.Trees[pos]; !ok {
		return false
	}

	pos = Position{X: treePos.X + spaces, Y: treePos.Y + spaces}
	if _, ok := a.Trees[pos]; !ok {
		return false
	}

	return true
}

func (a *Afforestation) CountRotatedSquares(treePos Position, spaces int) int {
	if spaces == 0 {
		return 0
	}

	var result int
	for i := range spaces {
		if i == 0 {
			continue
		}

		if treePos.X+spaces-i >= a.Length {
			continue
		}

		if treePos.Y+spaces-i >= a.Height {
			continue
		}

		var pos Position

		pos = Position{X: treePos.X + spaces - i, Y: treePos.Y + i}
		if _, ok := a.Trees[pos]; !ok {
			continue
		}

		pos = Position{X: treePos.X - i, Y: treePos.Y + spaces - i}
		if _, ok := a.Trees[pos]; !ok {
			continue
		}

		pos = Position{X: treePos.X + spaces - 2*i, Y: treePos.Y + spaces}
		if _, ok := a.Trees[pos]; !ok {
			continue
		}

		result++
	}

	return result
}
