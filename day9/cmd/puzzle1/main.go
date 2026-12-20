package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
)

const (
	directionAbove = iota
	directionBelow
	directionLeft
	directionRight
)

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
	for {
		count := replaceDamagedTraces(mainBoard, true)
		count += replaceDamagedTraces(mainBoard, false)
		if count == 0 {
			break
		}
	}
	answer := calcPrintTime(mainBoard)
	fmt.Printf("answer = %d\n", answer)
}

func replaceDamagedTraces(mainBoard [][]rune, possibly bool) int {
	var count int
	for y := range len(mainBoard) {
		for x := range len(mainBoard) {
			if mainBoard[y][x] != '.' {
				continue
			}
			directions := determineConnectionDirections(mainBoard, y, x, possibly)
			if len(directions) != 2 {
				continue
			}
			if directions[0] == directionAbove && directions[1] == directionLeft {
				mainBoard[y][x] = 'J'
				count++
				continue
			}
			if directions[0] == directionAbove && directions[1] == directionRight {
				mainBoard[y][x] = 'L'
				count++
				continue
			}
			if directions[0] == directionBelow && directions[1] == directionLeft {
				mainBoard[y][x] = '7'
				count++
				continue
			}
			if directions[0] == directionBelow && directions[1] == directionRight {
				mainBoard[y][x] = 'F'
				count++
				continue
			}
			if directions[0] == directionAbove && directions[1] == directionBelow {
				mainBoard[y][x] = '|'
			}
			if directions[0] == directionLeft && directions[1] == directionRight {
				mainBoard[y][x] = '-'
			}
		}
	}
	return count
}

func determineConnectionDirections(mainBoard [][]rune, y, x int, possibly bool) []int {
	directions := make([]int, 0)
	if canConnectAbove(mainBoard, y, x, possibly) {
		directions = append(directions, directionAbove)
	}
	if canConnectBelow(mainBoard, y, x, possibly) {
		directions = append(directions, directionBelow)
	}
	if canConnectLeft(mainBoard, y, x, possibly) {
		directions = append(directions, directionLeft)
	}
	if canConnectRight(mainBoard, y, x, possibly) {
		directions = append(directions, directionRight)
	}
	slices.Sort(directions)
	return directions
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
