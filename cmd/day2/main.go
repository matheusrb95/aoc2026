package main

import (
	"fmt"
)

var colorIndex = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

const (
	pattern string = "roygbv"

	// input string = "roygbv"
	// input string = "vbgyor"
	// input string = "vvvvvv"

	// input string = "rybryb"
	// input string = "vrvbvg"
	// input string = "groovyyoyo"
	// input string = "roygbvroygbvroygbv"

	input string = "ovrvgogrovygooyoggoyyygvyvgogorygrggooyogyrrvggggroogggogrvvgggyvygvogrvvooovggryoooggorgogoygrrrrogvoooyovvvoorvyggyygrooogoooyygyygyvrrvyovgryvggvoryyogvvovyvgryorrrggovygvyvyorrogoroovvyoggyoyyoyovvgovoorgvrrrgooogvgvyrvvvoyyggyvgrvgvryyoyyryvggvrvoryogggogroogvygyorgyyyogrygogyyvoogrgvggoovvgoovygrggyoyrrvogooyrgygogygggogoyvyovoggryvogyovyorggggoggrygooyyooyyygryrvgogggovoororggyogorygggvyryrogoyovgyrvoygogoyvrvvyooyooogvoovvvyoogrroovorrgooggggggovrgoovooryvyyryrorvgvyrgrgrgooygygorogygggovyrvygogyygrrrgggygrooorgovygoryyoyoooyvgygvrvrvgoyoyogygrogyogrogoyvgoroggygvgvoroyvroyrgvoyorrorroygrgovgvooyrrvyrrvgvyovyyoryogrygrrgvygogvyrogvvogyovoygrgvoyggoogovyyygyvyroryrvvvyyyorvygooggrvggrryoyvrrrrgygyoroorgrygyrrgrvgovyoooygrroovyvogyvvvrgvryggyyggryoovyvygrryoroggvrygggoogogyvyrgoggrgoyorrggvgorgvorrorogrovvvoyyygogvggrovvyyvrooyygoygryrgrgrgyogvogoggyovovovrrygrvoogyvrgyvrryvyoyygvvyogyryroyrryvogvogvygyyrvgoovrgoogygyyvogoovorrgyyyyvgggvrovgooovvrororvvoyrvogvgovovryvgygoygogggggvgvygooyovyr"
)

func main() {
	part1()
	part2()
}

func part1() {
	var total int
	current := 'r'
	for _, instruction := range input {
		total += distance(current, instruction)
		current = instruction
	}

	fmt.Printf("part 1: %d\n", total)
}

func part2() {
	remainingInstructions := make(map[rune]int, len(pattern))
	for _, instruction := range input {
		remainingInstructions[instruction]++
	}

	current := 'r'

	var total int
	for range len(input) {
		c := candidate(remainingInstructions, current)
		remainingInstructions[current]--
		total += distance(current, c)
		current = c
	}

	fmt.Printf("part 2: %d\n", total)
}

func candidate(remainingInstructions map[rune]int, current rune) rune {
	var result rune
	var longestDistance int
	for _, r := range pattern {
		if remainingInstructions[r] == 0 {
			continue
		}

		if remainingInstructions[current] != 0 {
			return current
		}

		dist := distance(current, r)
		if dist > longestDistance {
			longestDistance = dist
			result = r
		}
	}

	return result
}

func distance(current, instruction rune) int {
	index, ok := colorIndex[current]
	if !ok {
		return 0
	}

	if _, ok := colorIndex[instruction]; !ok {
		return 0
	}

	var distance int
	for {
		index++
		if index >= 6 {
			index = 0
		}

		distance++

		if rune(pattern[index]) == instruction {
			break
		}
	}

	return distance
}
