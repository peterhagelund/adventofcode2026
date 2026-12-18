package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var (
	isAt      = regexp.MustCompile(`at (\d+),(\d+)`)
	isFrom    = regexp.MustCompile(`(\+\d+|\-\d+),(\+\d+|\-\d+) from ([A-Z]+)`)
	isBetween = regexp.MustCompile(`between ([A-Z]+) and ([A-Z]+)`)
)

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	instructions := make(map[string]string)
	for scanner.Scan() {
		text := scanner.Text()
		parts := strings.SplitN(text, " is ", 2)
		instructions[parts[0]] = parts[1]
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	x, y := getLocationOf(instructions, "SHOVEL")
	fmt.Printf("answer = %d, %d\n", x, y)
}

func getLocationOf(instructions map[string]string, name string) (int, int) {
	instruction := instructions[name]
	match := isAt.FindStringSubmatch(instruction)
	if len(match) > 0 {
		x, _ := strconv.Atoi(match[1])
		y, _ := strconv.Atoi(match[2])
		return x, y
	}
	match = isFrom.FindStringSubmatch(instruction)
	if len(match) > 0 {
		deltaX, _ := strconv.Atoi(match[1])
		deltaY, _ := strconv.Atoi(match[2])
		otherX, otherY := getLocationOf(instructions, match[3])
		x := otherX + deltaX
		y := otherY + deltaY
		return x, y
	}
	match = isBetween.FindStringSubmatch(instruction)
	if len(match) > 0 {
		x1, y1 := getLocationOf(instructions, match[1])
		x2, y2 := getLocationOf(instructions, match[2])
		x := (x1 + x2) / 2
		y := (y1 + y2) / 2
		return x, y
	}
	return 0, 0
}
