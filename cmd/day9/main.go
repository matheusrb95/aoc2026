package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
)

const inputPath = "input.txt"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	pcb, err := loadPCB()
	if err != nil {
		return fmt.Errorf("load damaged pcb: %w", err)
	}

	pcb.determineTraces()

	fmt.Printf("print time: %d\n", pcb.calculatePrintTime())

	return nil
}

type PCB map[Position]rune

func loadPCB() (PCB, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	result := make(map[Position]rune)

	var y int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		for x, r := range line {
			result[Position{X: x, Y: y}] = r
		}

		y++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner err: %w", err)
	}

	return result, nil
}

func (pcb PCB) determineTraces() {
	var updated bool

	for y := 0; ; y++ {
		if _, ok := pcb[Position{X: 0, Y: y}]; !ok {
			break
		}

		for x := 0; ; x++ {
			pos := Position{X: x, Y: y}
			trace, ok := pcb[pos]
			if !ok {
				break
			}

			if trace != '.' {
				continue
			}

			pUp := Position{X: pos.X, Y: pos.Y - 1}
			pDown := Position{X: pos.X, Y: pos.Y + 1}
			pLeft := Position{X: pos.X - 1, Y: pos.Y}
			pRight := Position{X: pos.X + 1, Y: pos.Y}

			var candidates []rune

			if fTrace(pcb[pUp], pcb[pDown], pcb[pLeft], pcb[pRight]) {
				candidates = append(candidates, 'F')
			}

			if sevenTrace(pcb[pUp], pcb[pDown], pcb[pLeft], pcb[pRight]) {
				candidates = append(candidates, '7')
			}

			if lTrace(pcb[pUp], pcb[pDown], pcb[pLeft], pcb[pRight]) {
				candidates = append(candidates, 'L')
			}

			if jTrace(pcb[pUp], pcb[pDown], pcb[pLeft], pcb[pRight]) {
				candidates = append(candidates, 'J')
			}

			if horizontalTrace(pcb[pUp], pcb[pDown], pcb[pLeft], pcb[pRight]) {
				candidates = append(candidates, '-')
			}

			if verticalTrace(pcb[pUp], pcb[pDown], pcb[pLeft], pcb[pRight]) {
				candidates = append(candidates, '|')
			}

			if len(candidates) > 1 {
				continue
			}

			if len(candidates) == 1 {
				pcb[pos] = candidates[0]
				updated = true
			}
		}
	}

	if updated {
		pcb.determineTraces()
	}
}

var empty = rune(0)

func fTrace(up, down, left, right rune) bool {
	if !slices.Contains([]rune{'L', 'J', '-', '#', '.', empty}, up) {
		return false
	}

	if !slices.Contains([]rune{'L', 'J', '|', '.'}, down) {
		return false
	}

	if !slices.Contains([]rune{'7', 'J', '|', '#', '.', empty}, left) {
		return false
	}

	if !slices.Contains([]rune{'7', 'J', '-', '.'}, right) {
		return false
	}

	return true
}

func sevenTrace(up, down, left, right rune) bool {
	if !slices.Contains([]rune{'L', 'J', '-', '#', '.', empty}, up) {
		return false
	}

	if !slices.Contains([]rune{'L', 'J', '|', '.'}, down) {
		return false
	}

	if !slices.Contains([]rune{'F', 'L', '-', '.'}, left) {
		return false
	}

	if !slices.Contains([]rune{'F', 'L', '|', '#', '.', empty}, right) {
		return false
	}

	return true
}

func lTrace(up, down, left, right rune) bool {
	if !slices.Contains([]rune{'F', '7', '|', '.'}, up) {
		return false
	}

	if !slices.Contains([]rune{'F', '7', '-', '#', '.', empty}, down) {
		return false
	}

	if !slices.Contains([]rune{'7', 'J', '|', '#', '.', empty}, left) {
		return false
	}

	if !slices.Contains([]rune{'7', 'J', '-', '.'}, right) {
		return false
	}

	return true
}

func jTrace(up, down, left, right rune) bool {
	if !slices.Contains([]rune{'F', '7', '|', '.'}, up) {
		return false
	}

	if !slices.Contains([]rune{'F', '7', '-', '#', '.', empty}, down) {
		return false
	}

	if !slices.Contains([]rune{'F', 'L', '-', '.'}, left) {
		return false
	}

	if !slices.Contains([]rune{'F', 'L', '|', '#', '.', empty}, right) {
		return false
	}

	return true
}

func horizontalTrace(up, down, left, right rune) bool {
	if !slices.Contains([]rune{'L', 'J', '-', '#', '.', empty}, up) {
		return false
	}

	if !slices.Contains([]rune{'7', 'F', '-', '#', '.', empty}, down) {
		return false
	}

	if !slices.Contains([]rune{'F', 'L', '-', '.'}, left) {
		return false
	}

	if !slices.Contains([]rune{'7', 'J', '-', '.'}, right) {
		return false
	}

	return true
}

func verticalTrace(up, down, left, right rune) bool {
	if !slices.Contains([]rune{'F', '7', '|', '.'}, up) {
		return false
	}

	if !slices.Contains([]rune{'L', 'J', '|', '.'}, down) {
		return false
	}

	if !slices.Contains([]rune{'7', 'J', '|', '#', '.', empty}, left) {
		return false
	}

	if !slices.Contains([]rune{'F', 'L', '|', '#', '.', empty}, right) {
		return false
	}

	return true
}

var basePrintTimes = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func (pcb PCB) calculatePrintTime() int {
	var result int

	for pos, trace := range pcb {
		if trace == '.' || trace == '#' {
			continue
		}

		result += basePrintTimes[trace] * positionFactor(pos)
	}

	return result
}

func positionFactor(p Position) int {
	return 1 + p.Y + 1000*p.X
}
