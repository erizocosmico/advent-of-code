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

//go:embed inputs/05.txt
var input string

func main() {
	buttons, err := parse(input)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 01:", solvePart1(buttons))
	fmt.Println("Part 02:", solvePart2(buttons))
}

type Button interface {
	Apply(int) int
}

type Append int

func (b Append) Apply(current int) int {
	return current*10 + int(b)
}

type Multiply int

func (b Multiply) Apply(current int) int {
	return current * int(b)
}

type Divide int

func (b Divide) Apply(current int) int {
	return current / int(b)
}

type Replace struct {
	From int
	To   int
}

func (b Replace) Apply(current int) int {
	s := strconv.Itoa(current)
	s = strings.ReplaceAll(s, strconv.Itoa(b.From), strconv.Itoa(b.To))
	result, _ := strconv.Atoi(s)
	return result
}

type Oct struct{}

func (Oct) Apply(current int) int {
	s := strconv.FormatInt(int64(current), 8)
	result, _ := strconv.Atoi(s)
	return result
}

type Bksp struct{}

func (Bksp) Apply(current int) int {
	return current / 10
}

func parse(input string) ([]Button, error) {
	parts := strings.Split(input, " ")
	var buttons = make([]Button, 0, len(parts))
	for _, p := range parts {
		b, err := parseButton(p)
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, b)
	}
	return buttons, nil
}

func parseButton(btn string) (Button, error) {
	btn = strings.Trim(btn, "[]")
	switch true {
	case btn == "oct":
		return Oct{}, nil
	case btn == "bksp":
		return Bksp{}, nil
	case btn[0] == '*':
		n, err := strconv.Atoi(btn[1:])
		if err != nil {
			return nil, fmt.Errorf("could not parse multiply button [%s]: %w", btn, err)
		}
		return Multiply(n), nil
	case btn[0] == '/':
		n, err := strconv.Atoi(btn[1:])
		if err != nil {
			return nil, fmt.Errorf("could not parse divide button [%s]: %w", btn, err)
		}
		return Divide(n), nil
	case strings.Contains(btn, "->"):
		parts := strings.Split(btn, "->")
		if len(parts) != 2 {
			return nil, fmt.Errorf("could not parse replace button [%s]", btn)
		}

		from, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("could not parse replace button [%s]: %w", btn, err)
		}

		to, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("could not parse replace button [%s]: %w", btn, err)
		}

		return Replace{From: from, To: to}, nil
	default:
		n, err := strconv.Atoi(btn)
		if err != nil {
			return nil, fmt.Errorf("could not parse append button [%s]: %w", btn, err)
		}
		return Append(n), nil
	}
}

type Buttons []Button

func (b Buttons) Apply(current int) int {
	for _, btn := range b {
		current = btn.Apply(current)
	}
	return current
}

func solvePart1(buttons []Button) int {
	var seen = make(map[int]bool)
	var total int

	prev := []Buttons{{}}

	for length := 1; length <= 3; length++ {
		var next []Buttons
		for _, seq := range prev {
			for _, b := range buttons {
				curr := append(slices.Clone(seq), b)
				if result := curr.Apply(0); !seen[result] {
					total += result
					seen[result] = true
				}
				next = append(next, curr)
			}
		}
		prev = next
	}

	return total
}

func solvePart2(buttons []Button) int {
	var seen = make(map[int]bool)
	var queue = []int{0}
	var total int

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, b := range buttons {
			result := b.Apply(v)
			if result > 9999 {
				result = v
			}
			if !seen[result] {
				seen[result] = true
				total += result
				queue = append(queue, result)
			}
		}
	}

	return total
}
