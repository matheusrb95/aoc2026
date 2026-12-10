package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

const inputPath string = "input.txt"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	regions, err := loadRegionsFromFile()
	if err != nil {
		return err
	}

	total := 1
	for _, region := range regions {
		//region.Print()
		total *= region.determineRobotsPathLength()
	}

	fmt.Println(total)

	return nil
}

type Region struct {
	paths    map[Position]struct{}
	crystals map[Position]struct{}
	robots   map[Position]struct{}
	shelters map[Position]struct{}
}

func newRegion() Region {
	return Region{
		paths:    make(map[Position]struct{}),
		crystals: make(map[Position]struct{}),
		robots:   make(map[Position]struct{}),
		shelters: make(map[Position]struct{}),
	}
}

func loadRegionsFromFile() ([]Region, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	var result []Region
	var y int
	region := newRegion()

	closeRegion := func() {
		if len(region.paths)+len(region.crystals)+len(region.robots)+len(region.shelters) > 0 {
			result = append(result, region)
		}

		region = newRegion()
		y = 0
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			closeRegion()
			continue
		}

		for x, r := range line {
			switch r {
			case '.':
				region.paths[Position{X: x, Y: y}] = struct{}{}
			case '#':
				region.crystals[Position{X: x, Y: y}] = struct{}{}
			case '@':
				region.robots[Position{X: x, Y: y}] = struct{}{}
			case 'S':
				region.shelters[Position{X: x, Y: y}] = struct{}{}
			}
		}

		y++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner err: %w", err)
	}

	closeRegion()

	return result, nil
}

func (r *Region) determineRobotsPathLength() int {
	var total int
	for robot := range r.robots {
		path, ok := findPathToShelter(r, robot)
		if !ok {
			continue
		}

		total += len(path) - 1
	}

	return total
}

var directions = []Position{
	{X: 0, Y: -1}, // up
	{X: 0, Y: 1},  // down
	{X: 1, Y: 0},  // right
	{X: -1, Y: 0}, // left
}

func findPathToShelter(region *Region, robot Position) (map[Position]struct{}, bool) {
	visited := map[Position]struct{}{robot: {}}
	parent := make(map[Position]Position)
	queue := []Position{robot}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, d := range directions {
			next := Position{X: current.X + d.X, Y: current.Y + d.Y}

			if has(visited, next) {
				continue
			}

			if has(region.shelters, next) {
				parent[next] = current
				return buildPath(parent, robot, next), true
			}

			if has(region.paths, next) {
				visited[next] = struct{}{}
				parent[next] = current
				queue = append(queue, next)
			}
		}
	}

	return nil, false
}

func buildPath(parent map[Position]Position, start, end Position) map[Position]struct{} {
	path := map[Position]struct{}{end: {}}

	for cur := end; cur != start; {
		cur = parent[cur]
		path[cur] = struct{}{}
	}

	return path
}

func (r *Region) Print() {
	var maxX, maxY int
	for _, set := range []map[Position]struct{}{r.paths, r.crystals, r.robots, r.shelters} {
		for pos := range set {
			if pos.X > maxX {
				maxX = pos.X
			}
			if pos.Y > maxY {
				maxY = pos.Y
			}
		}
	}

	var sb strings.Builder
	for y := 0; y <= maxY; y++ {
		for x := 0; x <= maxX; x++ {
			pos := Position{X: x, Y: y}

			switch {
			case has(r.robots, pos):
				sb.WriteByte('@')
			case has(r.shelters, pos):
				sb.WriteByte('S')
			case has(r.crystals, pos):
				sb.WriteByte('#')
			case has(r.paths, pos):
				sb.WriteByte('.')
			default:
				sb.WriteByte(' ')
			}
		}
		sb.WriteByte('\n')
	}

	fmt.Print(sb.String())
}

func has(set map[Position]struct{}, pos Position) bool {
	_, ok := set[pos]
	return ok
}
