//go:build ignore

package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed inputs/02.txt
var input string

func main() {
	fmt.Println("Part 01:", run(input))
	fmt.Println("Part 02:", rearrange(input))
}

func run(program string) int {
	var result int
	curr := 'r'
	for _, instruction := range program {
		if instruction == curr {
			result += len(pattern)
		} else {
			result += distance(curr, instruction)
			curr = instruction
		}
	}
	return result
}

func rearrange(program string) int {
	var counts = make(map[rune]int)
	var total = len(program)
	for _, r := range []rune(program) {
		counts[r]++
	}

	var distance int
	curr := 'r'

	for total > 0 {
		candidates := farthest(curr)
		for i, c := range candidates {
			if counts[c] > 0 {
				counts[c]--
				total--
				curr = c
				distance += len(pattern) - i
				break
			}
		}
	}

	return distance
}

const pattern = "roygbv"

func distance(current, next rune) int {
	var distance int
	for i := strings.IndexRune(pattern, current); rune(pattern[i]) != next; {
		distance++
		if i == len(pattern)-1 {
			i = 0
		} else {
			i++
		}
	}
	return distance
}

func farthest(current rune) []rune {
	var result = []rune{current}
	for i := strings.IndexRune(pattern, current); ; {
		if i == 0 {
			i = len(pattern)
			continue
		}

		if rune(pattern[i-1]) == current {
			break
		}

		result = append(result, rune(pattern[i-1]))
		i--
	}
	return result
}
