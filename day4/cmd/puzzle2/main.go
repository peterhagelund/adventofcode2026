package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	var builder strings.Builder
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		builder.WriteString(scanner.Text())
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	barcode := []rune(builder.String())
	answer := numberOfInstructions(barcode)
	fmt.Printf("answer = %d\n", answer)
}

func numberOfInstructions(barcode []rune) int {
	for l := 1; l <= len(barcode); l++ {
		parts := splitBarcode(barcode, l)
		good := true
		for i := 0; good && i < l; i++ {
			r := '?'
			for _, part := range parts {
				if part[i] == '?' {
					continue
				}
				if r == '?' {
					r = part[i]
					continue
				}
				if r == part[i] {
					continue
				}
				good = false
				break
			}
		}
		if good {
			return l
		}
	}
	return 0
}

func splitBarcode(barcode []rune, l int) [][]rune {
	for len(barcode)%l != 0 {
		barcode = append(barcode, '?')
	}
	parts := make([][]rune, 0, l)
	for i := 0; i < len(barcode); i += l {
		part := barcode[i : i+l]
		parts = append(parts, part)
	}
	return parts
}
