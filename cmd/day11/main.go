package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	inputPath  string = "input.txt"
	itemNumber int    = 2026
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	instructions, err := loadInstructionsFromFile()
	if err != nil {
		return fmt.Errorf("read instructions: %w", err)
	}

	id, err := part1(instructions)
	if err != nil {
		return fmt.Errorf("part1: %w", err)
	}
	fmt.Printf("part 1: %d\n", id)

	total, err := part2(instructions)
	if err != nil {
		return fmt.Errorf("part2: %w", err)
	}
	fmt.Printf("part2: %d\n", total)

	return nil
}

func loadInstructionsFromFile() ([]string, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	var result []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		result = append(result, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner err: %w", err)
	}

	return result, nil
}

func part1(instructions []string) (int, error) {
	acc := itemNumber
	var err error

	for _, instruction := range instructions {
		acc, err = executeInstruction(acc, instruction)
		if err != nil {
			return 0, fmt.Errorf("execute instruction: %w", err)
		}
	}

	return acc, nil
}

func executeInstruction(acc int, instruction string) (int, error) {
	if strings.Contains(instruction, " if ") {
		cond, err := applyCondition(acc, instruction)
		if err != nil {
			return 0, fmt.Errorf("apply condition: %w", err)
		}

		if !cond {
			return acc, nil
		}
	}

	result, err := applyOperation(acc, instruction)
	if err != nil {
		return 0, err
	}

	return result, nil
}

// acc < X || acc > X
func applyCondition(acc int, instruction string) (bool, error) {
	X, operator, err := findXAndConditionOperator(instruction)
	if err != nil {
		return false, fmt.Errorf("find x and condition operator: %w", err)
	}

	switch operator {
	case ">":
		return acc > X, nil
	case "<":
		return acc < X, nil
	default:
		return false, fmt.Errorf("invalid operator %q", operator)
	}
}

func findXAndConditionOperator(instruction string) (int, string, error) {
	parts := strings.Split(instruction, " ")

	if len(parts) != 9 {
		return 0, "", fmt.Errorf("invalid instruction %q", instruction)
	}

	operator := parts[7]
	if operator != ">" && operator != "<" {
		return 0, "", fmt.Errorf("invalid operator: %q", operator)
	}

	strX := parts[8]

	X, err := strconv.Atoi(strX)
	if err != nil {
		return 0, "", fmt.Errorf("invalid X value: %q", strX)
	}

	return X, operator, nil
}

// acc = X - acc || acc = acc + X
func applyOperation(acc int, instruction string) (int, error) {
	X, operator, err := findXAndOperator(instruction)
	if err != nil {
		return 0, fmt.Errorf("find x and operator: %w", err)
	}

	switch operator {
	case "-":
		return X - acc, nil
	case "+":
		return acc + X, nil
	default:
		return 0, fmt.Errorf("invalid operator %q", operator)
	}
}

func findXAndOperator(instruction string) (int, string, error) {
	parts := strings.Split(instruction, " ")

	if len(parts) < 5 {
		return 0, "", fmt.Errorf("invalid instruction %q", instruction)
	}

	var strX string

	operator := parts[3]
	switch operator {
	case "-":
		strX = parts[2]
	case "+":
		strX = parts[4]
	default:
		return 0, "", fmt.Errorf("invalid operator %q", operator)
	}

	X, err := strconv.Atoi(strX)
	if err != nil {
		return 0, "", fmt.Errorf("invalid X value: %q", strX)
	}

	return X, operator, nil
}

func part2(instructions []string) (int, error) {
	reversedInstructions := make([]string, len(instructions))
	copy(reversedInstructions, instructions)
	slices.Reverse(reversedInstructions)

	var result int

	var function func(int, []string) error
	function = func(Y int, instructions []string) error {
		for i, instruction := range instructions {
			candidate, err := applyRevenseOperation(Y, instruction)
			if err != nil {
				return fmt.Errorf("apply reverse operation: %w", err)
			}

			if strings.Contains(instruction, " if ") {
				candidateValid, err := applyCondition(candidate, instruction)
				if err != nil {
					return fmt.Errorf("apply candidate condition: %w", err)
				}

				yValid, err := applyCondition(Y, instruction)
				if err != nil {
					return fmt.Errorf("apply y condition: %w", err)
				}

				switch {
				case !candidateValid && !yValid:
					continue
				case !candidateValid && yValid:
					return nil
				case candidateValid && yValid:
					Y = candidate
					continue
				case candidateValid && !yValid:
					if err = function(Y, instructions[i+1:]); err != nil {
						return fmt.Errorf("recursive call: %w", err)
					}
				}
			}

			Y = candidate
		}

		result++

		return nil
	}

	if err := function(itemNumber, reversedInstructions); err != nil {
		return 0, fmt.Errorf("function: %w", err)
	}

	return result, nil
}

// Y = X - acc || Y = acc + X
func applyRevenseOperation(Y int, instruction string) (int, error) {
	X, operator, err := findXAndOperator(instruction)
	if err != nil {
		return 0, fmt.Errorf("find x and operator: %w", err)
	}

	switch operator {
	case "-":
		return X - Y, nil
	case "+":
		return Y - X, nil
	default:
		return 0, fmt.Errorf("invalid operator %q", operator)
	}
}
