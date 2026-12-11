package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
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
			return 0, fmt.Errorf("evaluate: %w", err)
		}
	}

	return acc, nil
}

func executeInstruction(acc int, instruction string) (int, error) {
	parts := strings.Split(instruction, " if ")
	if len(parts) == 2 {
		cond, err := applyCondition(acc, parts[1])
		if err != nil {
			return 0, fmt.Errorf("")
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

	if len(parts) != 3 {
		return 0, "", fmt.Errorf("invalid instruction %q", instruction)
	}

	operator := parts[1]
	if operator != ">" && operator != "<" {
		return 0, "", fmt.Errorf("invalid operator: %q", operator)
	}

	strX := parts[2]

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
