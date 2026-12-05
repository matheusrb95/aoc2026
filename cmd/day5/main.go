package main

import (
	"fmt"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const input string = "[*5] [6] [0->9] [/3] [1->9] [bksp] [oct] [*6] [7]"

func main() {
	part1()
	part2()
}

func part2() {
	missing := Stack{items: []int{0}}
	visited := map[int]struct{}{0: {}}
	ops, err := defineOperations(strings.Split(input, " "))
	if err != nil {
		log.Fatal(err)
	}

	for !missing.Empty() {
		number, err := missing.Top()
		if err != nil {
			break
		}
		missing.Pop()

		for _, op := range ops {
			result := op.Run(number)

			if result > 9999 {
				continue
			}

			if _, ok := visited[result]; ok {
				continue
			}

			visited[result] = struct{}{}
			missing.Push(result)
		}
	}

	var total int
	for number := range visited {
		total += number
	}
	fmt.Println(total)
}

func defineOperation(button string) (Operation, error) {
	numbers, err := extractNumbers(button)
	if err != nil {
		return Operation{}, err
	}

	var a, b int
	switch {
	case len(numbers) == 1:
		a = numbers[0]
	case len(numbers) == 2:
		a = numbers[0]
		b = numbers[1]
	}

	var result Operation

	switch {
	case strings.Contains(button, "*"):
		result = Operation{a: a, b: b, operation: multiply}
	case strings.Contains(button, "/"):
		result = Operation{a: a, b: b, operation: divide}
	case strings.Contains(button, "->"):
		result = Operation{a: a, b: b, operation: replace}
	case strings.Contains(button, "bksp"):
		result = Operation{operation: backspace}
	case strings.Contains(button, "oct"):
		result = Operation{operation: octal}
	default:
		result = Operation{a: a, b: b, operation: appendNumber}
	}

	return result, nil
}

func part1() {
	instructions := strings.Split(input, " ")
	combinations := combinationsWithRepetition(instructions, 3)

	possibleNumbers := make(map[int]struct{})
	for _, arrangement := range combinations {
		operations, err := defineOperations(arrangement)
		if err != nil {
			log.Fatal(err)
		}

		var current int
		for _, o := range operations {
			current = o.Run(current)
		}

		possibleNumbers[current] = struct{}{}
	}

	var total int
	for number := range possibleNumbers {
		total += number
	}
	fmt.Println(total)
}

func combinationsWithRepetition[T any](items []T, k int) [][]T {
	var result [][]T
	current := make([]T, k)

	var generate func(pos int)
	generate = func(pos int) {
		if pos == k {
			cp := make([]T, k)
			copy(cp, current)
			result = append(result, cp)
			return
		}
		for _, item := range items {
			current[pos] = item
			generate(pos + 1)
		}
	}

	generate(0)

	return result
}

type Operation struct {
	a         int
	b         int
	operation func(current, a, b int) int
}

func (o Operation) Run(current int) int {
	return o.operation(current, o.a, o.b)
}

func defineOperations(instructions []string) ([]Operation, error) {
	result := make([]Operation, len(instructions))

	for i, instruction := range instructions {
		numbers, err := extractNumbers(instruction)
		if err != nil {
			return nil, err
		}

		var a, b int
		switch {
		case len(numbers) == 1:
			a = numbers[0]
		case len(numbers) == 2:
			a = numbers[0]
			b = numbers[1]
		}

		switch {
		case strings.Contains(instruction, "*"):
			result[i] = Operation{a: a, b: b, operation: multiply}
		case strings.Contains(instruction, "/"):
			result[i] = Operation{a: a, b: b, operation: divide}
		case strings.Contains(instruction, "->"):
			result[i] = Operation{a: a, b: b, operation: replace}
		case strings.Contains(instruction, "bksp"):
			result[i] = Operation{operation: backspace}
		case strings.Contains(instruction, "oct"):
			result[i] = Operation{operation: octal}
		default:
			result[i] = Operation{a: a, b: b, operation: appendNumber}
		}
	}

	return result, nil
}

var reNum = regexp.MustCompile(`\d+`)

func extractNumbers(s string) ([]int, error) {
	matches := reNum.FindAllString(s, -1)

	nums := make([]int, 0, len(matches))

	for _, m := range matches {
		n, err := strconv.Atoi(m)
		if err != nil {
			return nil, err
		}

		nums = append(nums, n)
	}

	return nums, nil
}

func appendNumber(current, a, _ int) int {
	if current == 0 {
		return a
	}

	result, _ := strconv.Atoi(fmt.Sprintf("%d%d", current, a))

	return result
}

func multiply(current, a, _ int) int {
	return current * a
}

func divide(current, a, _ int) int {
	return int(math.Floor(float64(current) / float64(a)))
}

func replace(current, a, b int) int {
	s := strconv.Itoa(current)
	strA := strconv.Itoa(a)
	strB := strconv.Itoa(b)

	result, _ := strconv.Atoi(strings.ReplaceAll(s, strA, strB))

	return result
}

func octal(current, _, _ int) int {
	if current == 0 {
		return 0
	}

	negative := current < 0
	if negative {
		current = -current
	}

	var result int
	place := 1
	for current > 0 {
		result += (current % 8) * place
		place *= 10
		current /= 8
	}

	if negative {
		return -result
	}

	return result
}

func backspace(current, _, _ int) int {
	if current < 10 {
		return 0
	}

	s := strconv.Itoa(current)

	result, _ := strconv.Atoi(s[:len(s)-1])

	return result
}
