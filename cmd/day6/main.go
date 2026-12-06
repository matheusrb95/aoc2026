package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strings"
)

const inputPath string = "input.txt"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	connections, err := loadConnections()
	if err != nil {
		return err
	}

	connections = makeBidirectional(connections)

	fmt.Printf("center: %s\n", findCenter(connections))

	fmt.Printf("coordinates: %s\n", findCoordinates(connections))

	return nil
}

func loadConnections() (map[string][]string, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	result := make(map[string][]string)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		origin, dests, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("invalid line %q: expected format origin-dest1,dest2", line)
		}

		result[origin] = strings.Split(dests, ",")
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner err: %w", err)
	}

	return result, nil
}

func makeBidirectional(connections map[string][]string) map[string][]string {
	result := make(map[string][]string, len(connections))

	for origin, dests := range connections {
		for _, dest := range dests {
			if !slices.Contains(result[origin], dest) {
				result[origin] = append(result[origin], dest)
			}

			if !slices.Contains(result[dest], origin) {
				result[dest] = append(result[dest], origin)
			}
		}
	}

	return result
}

func findCenter(connections map[string][]string) string {
	corners := findCorners(connections)

	cornerDistances := make([]map[string]int, 4)
	for i, corner := range corners {
		cornerDistances[i] = distancesFrom(corner, connections)
	}

	for origin, distance := range cornerDistances[0] {
		if cornerDistances[1][origin] != distance {
			continue
		}

		if cornerDistances[2][origin] != distance {
			continue
		}

		if cornerDistances[3][origin] != distance {
			continue
		}

		return origin
	}

	return ""
}

func findCorners(connections map[string][]string) []string {
	result := make([]string, 0, 4)

	for origin, dests := range connections {
		if len(dests) != 2 {
			continue
		}

		result = append(result, origin)
	}

	return result
}

func distancesFrom(start string, connections map[string][]string) map[string]int {
	queue := NewQueue()
	queue.Push(start)

	result := map[string]int{start: 0}

	for !queue.Empty() {
		origin, err := queue.Pop()
		if err != nil {
			break
		}

		for _, dest := range connections[origin] {
			if _, ok := result[dest]; ok {
				continue
			}

			result[dest] = result[origin] + 1
			queue.Push(dest)
		}
	}

	return result
}

func findCoordinates(connections map[string][]string) string {
	grid := determineOrientation(connections)

	raw1 := grid.coords("1")
	raw2 := grid.coords("2")
	raw3 := grid.coords("3")
	raw2026 := grid.coords("2026")

	target1 := Position{X: 47, Y: 30}
	target2 := Position{X: 29, Y: 59}
	target3 := Position{X: 56, Y: 35}

	transforms := []func(p Position) Position{
		func(p Position) Position { return Position{X: p.X, Y: p.Y} },
		func(p Position) Position { return Position{X: p.Y, Y: p.X} },
		func(p Position) Position { return Position{X: -p.X, Y: p.Y} },
		func(p Position) Position { return Position{X: -p.Y, Y: p.X} },
		func(p Position) Position { return Position{X: p.X, Y: -p.Y} },
		func(p Position) Position { return Position{X: p.Y, Y: -p.X} },
		func(p Position) Position { return Position{X: -p.X, Y: -p.Y} },
		func(p Position) Position { return Position{X: -p.Y, Y: -p.X} },
	}

	for _, t := range transforms {
		shift := target1.Sub(t(raw1))

		if t(raw2).Sum(shift) != target2 {
			continue
		}

		if t(raw3).Sum(shift) != target3 {
			continue
		}

		result := t(raw2026).Sum(shift)

		return fmt.Sprintf("%d,%d", result.X, result.Y)
	}

	return ""
}

type uvGrid struct {
	distA, distB map[string]int
	width        int
}

func (g uvGrid) coords(id string) Position {
	a, b := g.distA[id], g.distB[id]

	v := (a + b - (g.width - 1)) / 2
	u := a - v

	return Position{X: u, Y: v}
}

func determineOrientation(connections map[string][]string) uvGrid {
	corners := findCorners(connections)

	cornerA := corners[0]
	distancesA := distancesFrom(cornerA, connections)

	var cornerB string
	if distancesA[corners[1]] > distancesA[corners[2]] {
		cornerB = corners[2]
	} else {
		cornerB = corners[1]
	}

	distancesB := distancesFrom(cornerB, connections)

	W := distancesA[cornerB] + 1

	return uvGrid{distA: distancesA, distB: distancesB, width: W}
}

func candidatesFrom(known Position, distance int) map[Position]struct{} {
	result := make(map[Position]struct{})

	for dx := -distance; dx <= distance; dx++ {
		dy := distance - int(math.Abs(float64(dx)))

		result[known.Sum(Position{X: dx, Y: dy})] = struct{}{}
		result[known.Sum(Position{X: dx, Y: -dy})] = struct{}{}
	}

	return result
}
