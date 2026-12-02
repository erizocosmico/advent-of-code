//go:build ignore

package main

import (
	_ "embed"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
)

//go:embed inputs/01.txt
var input string

func main() {
	ids, err := parse(input)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", multiply(mostCommon(ids, 3)))
	fmt.Println("Part 2:", multiply(leastCommon(ids, 3)))
}

type frequency struct {
	id    int
	count int
}

func frequencies(ids []int) []frequency {
	var counts = make(map[int]int)
	for _, id := range ids {
		counts[id]++
	}

	var fs []frequency
	for id, count := range counts {
		fs = append(fs, frequency{id, count})
	}

	slices.SortFunc(fs, func(a, b frequency) int {
		return a.count - b.count
	})
	return fs
}

func mostCommon(ids []int, n int) []int {
	freqs := frequencies(ids)

	var result []int
	for _, f := range freqs[max(0, len(freqs)-n):] {
		result = append(result, f.id)
	}

	return result
}

func leastCommon(ids []int, n int) []int {
	freqs := frequencies(ids)

	var result []int
	for _, f := range freqs[0:min(len(freqs), n)] {
		result = append(result, f.id)
	}

	return result
}

func parse(input string) ([]int, error) {
	var result []int
	for n := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		id, err := strconv.Atoi(n)
		if err != nil {
			return nil, fmt.Errorf("could not parse id %q: %w", n, err)
		}
		result = append(result, id)
	}
	return result, nil
}

func multiply(numbers []int) int {
	var result = 1
	for _, n := range numbers {
		result *= n
	}
	return result
}
