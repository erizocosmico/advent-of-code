//go:build ignore

package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed inputs/04.txt
var input string

func main() {
	barcodes := strings.Split(strings.TrimSpace(input), "\n")
	fmt.Println("Part 01:", result(barcodes))
	fmt.Println("Part 02:", result([]string{strings.Join(barcodes, "")}))
}

func result(barcodes []string) int {
	var total int
	for _, b := range barcodes {
		total += requiredInstructions(b)
	}
	return total
}

func requiredInstructions(barcode string) int {
	for period := 1; period <= len(barcode); period++ {
		if matches(split(barcode, period)) {
			return period
		}
	}
	return len(barcode)
}

func split(barcode string, period int) []string {
	if len(barcode) <= period {
		return []string{barcode}
	}

	var result []string
	for i := 0; i < len(barcode); i += period {
		result = append(result, barcode[i:min(i+period, len(barcode))])
	}
	return result
}

func matches(parts []string) bool {
	seen := make([]rune, len(parts[0]))
	for _, part := range parts {
		for i := 0; i < len(part); i++ {
			ch := rune(part[i])
			if ch == '?' {
				continue
			}
			if seen[i] != 0 && seen[i] != ch {
				return false
			}
			seen[i] = ch
		}
	}
	return true
}
