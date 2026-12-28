package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const (
	directionAbove = iota
	directionBelow
	directionLeft
	directionRight
)

var connections = map[rune][4]bool{
	'|': {directionAbove: true, directionBelow: true},
	'-': {directionLeft: true, directionRight: true},
	'F': {directionBelow: true, directionRight: true},
	'7': {directionBelow: true, directionLeft: true},
	'L': {directionAbove: true, directionRight: true},
	'J': {directionAbove: true, directionLeft: true},
}

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	mainBoard := make([][]rune, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		row := []rune(scanner.Text())
		mainBoard = append(mainBoard, row)
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	if !completeMainBoard(mainBoard) {
		log.Fatal("no way to complete the main board")
	}
	answer := calcPrintTime(mainBoard)
	fmt.Printf("answer = %d\n", answer)
}

func completeMainBoard(mainBoard [][]rune) bool {
	filled := make([][2]int, 0)
	undo := func() {
		for _, p := range filled {
			mainBoard[p[0]][p[1]] = '.'
		}
	}
	var bestY, bestX int
	var best []rune
	for changed := true; changed; {
		changed = false
		best = nil
		for y := range mainBoard {
			for x := range mainBoard[y] {
				if mainBoard[y][x] != '.' {
					continue
				}
				traces := possibleTraces(mainBoard, y, x)
				switch {
				case len(traces) == 0:
					undo()
					return false
				case len(traces) == 1:
					mainBoard[y][x] = traces[0]
					filled = append(filled, [2]int{y, x})
					changed = true
				case best == nil || len(traces) < len(best):
					bestY, bestX, best = y, x, traces
				}
			}
		}
	}
	if best == nil {
		return true
	}
	for _, trace := range best {
		mainBoard[bestY][bestX] = trace
		if completeMainBoard(mainBoard) {
			return true
		}
	}
	mainBoard[bestY][bestX] = '.'
	undo()
	return false
}

// possibleTraces returns the traces that fit at y, x given its neighbors.
func possibleTraces(mainBoard [][]rune, y, x int) []rune {
	possible := [4]bool{
		directionAbove: canConnectAbove(mainBoard, y, x, true),
		directionBelow: canConnectBelow(mainBoard, y, x, true),
		directionLeft:  canConnectLeft(mainBoard, y, x, true),
		directionRight: canConnectRight(mainBoard, y, x, true),
	}
	required := [4]bool{
		directionAbove: canConnectAbove(mainBoard, y, x, false),
		directionBelow: canConnectBelow(mainBoard, y, x, false),
		directionLeft:  canConnectLeft(mainBoard, y, x, false),
		directionRight: canConnectRight(mainBoard, y, x, false),
	}
	traces := make([]rune, 0, 6)
	for _, trace := range "|-F7LJ" {
		fits := true
		for direction, connects := range connections[trace] {
			if connects && !possible[direction] || !connects && required[direction] {
				fits = false
				break
			}
		}
		if fits && !closesLoopEarly(mainBoard, y, x, trace) {
			traces = append(traces, trace)
		}
	}
	return traces
}

func closesLoopEarly(mainBoard [][]rune, y, x int, trace rune) bool {
	cy, cx, length := y, x, 0
	from := -1
	for {
		for direction, connects := range connections[trace] {
			if connects && direction != from {
				from = direction ^ 1
				break
			}
		}
		switch from {
		case directionBelow:
			cy--
		case directionAbove:
			cy++
		case directionRight:
			cx--
		case directionLeft:
			cx++
		}
		length++
		if cy == y && cx == x {
			return length < countTraces(mainBoard)
		}
		trace = mainBoard[cy][cx]
		if trace == '.' {
			return false
		}
	}
}

func countTraces(mainBoard [][]rune) int {
	var count int
	for _, row := range mainBoard {
		for _, tile := range row {
			if tile != '#' {
				count++
			}
		}
	}
	return count
}

func canConnectAbove(mainBoard [][]rune, y, x int, possibly bool) bool {
	if y == 0 {
		return false
	}
	switch mainBoard[y-1][x] {
	case '#':
		return false
	case 'F', '7', '|':
		return true
	case '.':
		return possibly
	}
	return false
}

func canConnectBelow(mainBoard [][]rune, y, x int, possibly bool) bool {
	if y == len(mainBoard)-1 {
		return false
	}
	switch mainBoard[y+1][x] {
	case '#':
		return false
	case 'L', 'J', '|':
		return true
	case '.':
		return possibly
	}
	return false
}

func canConnectLeft(mainBoard [][]rune, y, x int, possibly bool) bool {
	if x == 0 {
		return false
	}
	switch mainBoard[y][x-1] {
	case '#':
		return false
	case 'F', 'L', '-':
		return true
	case '.':
		return possibly
	}
	return false
}

func canConnectRight(mainBoard [][]rune, y, x int, possibly bool) bool {
	if x == len(mainBoard[y])-1 {
		return false
	}
	switch mainBoard[y][x+1] {
	case '#':
		return false
	case '7', 'J', '-':
		return true
	case '.':
		return possibly
	}
	return false
}

func calcPrintTime(mainBoard [][]rune) int {
	var printTime int
	for y := range len(mainBoard) {
		for x := range len(mainBoard[y]) {
			printTime += tracePrintTime(mainBoard[y][x]) * calcPositionFactor(y, x)
		}
	}
	return printTime
}

func tracePrintTime(trace rune) int {
	switch trace {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	}
	return 0
}

func calcPositionFactor(y, x int) int {
	return 1 + y + x*1000
}
