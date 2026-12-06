package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	program := scanner.Text()
	answer := 0
	pos := 'r'
	for len(program) > 0 {
		desired := desiredInstructions(pos)
		for _, instruction := range desired {
			var count int
			count, program = getInstructions(program, instruction)
			if count == 0 {
				continue
			}
			steps := steps(pos, instruction)
			pos = instruction
			if steps == 0 {
				answer += count * 6
			} else {
				answer += steps + (count-1)*6
			}
			break
		}
	}
	fmt.Printf("answer = %d\n", answer)
}

func steps(from, to rune) int {
	waypoints := []rune("roygbv")
	var steps int
	index := slices.Index(waypoints, from)
	for waypoints[index] != to {
		steps++
		index++
		if index == 6 {
			index = 0
		}
	}
	return steps
}

func getInstructions(program string, instruction rune) (int, string) {
	var count int
	var builder strings.Builder
	for _, r := range program {
		if r == instruction {
			count++
		} else {
			builder.WriteRune(r)
		}
	}
	return count, builder.String()
}

func desiredInstructions(pos rune) string {
	switch pos {
	case 'r':
		return "rvbgyo"
	case 'o':
		return "orvbgy"
	case 'y':
		return "yorvbg"
	case 'g':
		return "gyorvb"
	case 'b':
		return "bgyorv"
	default:
		return "vbgyor"
	}
}
