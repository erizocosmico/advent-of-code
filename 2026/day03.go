//go:build ignore

package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed inputs/03.txt
var input string

func main() {
	m := parse(input)
	fmt.Println("Part 01:", squares(m, false))
	fmt.Println("Part 02:", squares(m, true))
}

type Map [][]bool

func (m Map) isTree(x, y int) bool {
	return y >= 0 && y < len(m) && x >= 0 && x < len(m[y]) && m[y][x]
}

func parse(input string) Map {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	result := make(Map, len(lines))
	for i, l := range lines {
		row := make([]bool, len(l))
		for j, ch := range l {
			row[j] = ch == '#'
		}
		result[i] = row
	}
	return result
}

func squares(m Map, rotated bool) int {
	var total int
	for y := range m {
		for x := range m[y] {
			if !m.isTree(x, y) {
				continue
			}
			for a := 1; a < len(m); a++ {
				for b := 0; a+b < len(m) && (rotated || b == 0); b++ {
					if m.isTree(x+a, y+b) && m.isTree(x+a-b, y+a+b) && m.isTree(x-b, y+a) {
						total++
					}
				}
			}
		}
	}
	return total
}
