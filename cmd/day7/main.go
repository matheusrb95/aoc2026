package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const inputPath string = "input.txt"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ins, err := loadInstructions()
	if err != nil {
		return fmt.Errorf("load instructions: %w", err)
	}

	positions, err := ins.determinePositions()
	if err != nil {
		return fmt.Errorf("determine positions: %w", err)
	}

	fmt.Printf("SHOVEL position: (%d,%d)\n", positions["SHOVEL"].X, positions["SHOVEL"].Y)
	fmt.Printf("X position: (%d,%d)\n", positions["X"].X, positions["X"].Y)

	return nil
}

type Instructions struct {
	Absolute []string
	Relative []string
	Between  []string
}

func loadInstructions() (*Instructions, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	result := &Instructions{
		Absolute: make([]string, 0),
		Relative: make([]string, 0),
		Between:  make([]string, 0),
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		switch {
		case strings.Contains(line, " is at "):
			result.Absolute = append(result.Absolute, line)
		case strings.Contains(line, " from "):
			result.Relative = append(result.Relative, line)
		case strings.Contains(line, " is between "):
			result.Between = append(result.Between, line)
		default:
			return nil, fmt.Errorf("no match. line: %q", line)
		}

	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner err: %w", err)
	}

	return result, nil
}

func (ins Instructions) determinePositions() (map[string]Position, error) {
	result := make(map[string]Position)

	for {
		before := len(ins.Absolute) + len(ins.Relative) + len(ins.Between)
		var err error

		ins.Absolute, err = processPending(ins.Absolute, result, extractAbsolute)
		if err != nil {
			return nil, fmt.Errorf("process absolute pending: %w", err)
		}

		ins.Relative, err = processPending(ins.Relative, result, extractRelative)
		if err != nil {
			return nil, fmt.Errorf("process relative pending: %w", err)
		}

		ins.Between, err = processPending(ins.Between, result, extractBetween)
		if err != nil {
			return nil, fmt.Errorf("process between pending: %w", err)
		}

		_, shovelOK := result["SHOVEL"]
		_, xOK := result["X"]
		if shovelOK && xOK {
			return result, nil
		}

		if len(ins.Absolute)+len(ins.Relative)+len(ins.Between) == before {
			return nil, errors.New("impossible to determine SHOVEL and X position")
		}
	}
}

func processPending(items []string, positions map[string]Position, extract func(string, map[string]Position) (string, Position, error)) ([]string, error) {
	var pending []string

	for _, item := range items {
		id, pos, err := extract(item, positions)
		switch {
		case errors.Is(err, NotAvailableYetErr):
			pending = append(pending, item)
		case err != nil:
			return nil, err
		default:
			positions[id] = pos
		}
	}

	return pending, nil
}

// X is at 123,456
func extractAbsolute(s string, _ map[string]Position) (string, Position, error) {
	parts := strings.Split(s, " ")

	if len(parts) != 4 {
		return "", Position{}, fmt.Errorf("invalid instruction %q", s)
	}

	id := parts[0]

	strX, strY, ok := strings.Cut(parts[3], ",")
	if !ok {
		return "", Position{}, fmt.Errorf("invalid coords %q", parts[3])
	}

	x, err := strconv.Atoi(strX)
	if err != nil {
		return "", Position{}, fmt.Errorf("invalid x int: %q", strX)
	}

	y, err := strconv.Atoi(strY)
	if err != nil {
		return "", Position{}, fmt.Errorf("invalid y int: %q", strY)
	}

	pos := Position{X: x, Y: y}

	return id, pos, nil
}

var NotAvailableYetErr error = errors.New("not available yet")

// Y is -2,+8 from X
func extractRelative(s string, positions map[string]Position) (string, Position, error) {
	parts := strings.Split(s, " ")

	if len(parts) != 5 {
		return "", Position{}, fmt.Errorf("invalid instruction %q", s)
	}

	id := parts[0]
	relativeID := parts[4]

	strX, strY, ok := strings.Cut(parts[2], ",")
	if !ok {
		return "", Position{}, fmt.Errorf("invalid coords %q", parts[2])
	}

	x, err := strconv.Atoi(strX)
	if err != nil {
		return "", Position{}, fmt.Errorf("invalid x int: %q", strX)
	}

	y, err := strconv.Atoi(strY)
	if err != nil {
		return "", Position{}, fmt.Errorf("invalid y int: %q", strY)
	}

	if base, ok := positions[relativeID]; ok {
		return id, base.Sum(Position{X: x, Y: y}), nil
	}

	if target, ok := positions[id]; ok {
		return relativeID, target.Sum(Position{X: -x, Y: -y}), nil
	}

	return "", Position{}, NotAvailableYetErr
}

// Z is between X and Y
func extractBetween(s string, positions map[string]Position) (string, Position, error) {
	parts := strings.Split(s, " ")

	if len(parts) != 6 {
		return "", Position{}, fmt.Errorf("invalid instruction %q", s)
	}

	id := parts[0]
	betweenA := parts[3]
	betweenB := parts[5]

	a, aOK := positions[betweenA]
	b, bOK := positions[betweenB]
	z, zOK := positions[id]

	switch {
	case aOK && bOK:
		return id, a.Between(b), nil
	case zOK && aOK:
		return betweenB, Position{X: 2*z.X - a.X, Y: 2*z.Y - a.Y}, nil
	case zOK && bOK:
		return betweenA, Position{X: 2*z.X - b.X, Y: 2*z.Y - b.Y}, nil
	default:
		return "", Position{}, NotAvailableYetErr
	}
}
