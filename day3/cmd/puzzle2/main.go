package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	forest := make([][]rune, 0)
	for scanner.Scan() {
		row := []rune(scanner.Text())
		forest = append(forest, row)
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	size := len(forest)
	if size != len(forest[0]) {
		log.Fatal("bad puzzle input")
	}
	answer := 0
	for squareSize := 2; squareSize <= size; squareSize++ {
		for y := range size - squareSize + 1 {
			for x := range size - squareSize + 1 {
				for offset := range squareSize - 1 {
					topLeftY := y
					if topLeftY < 0 || topLeftY >= size {
						continue
					}
					topLeftX := x + offset
					if topLeftX < 0 || topLeftX >= size {
						continue
					}
					if forest[topLeftY][topLeftX] != '#' {
						continue
					}
					topRightY := y + offset
					if topRightY < 0 || topLeftY >= size {
						continue
					}
					topRightX := x + squareSize - 1
					if topRightX < 0 || topRightX >= size {
						continue
					}
					if forest[topRightY][topRightX] != '#' {
						continue
					}
					bottomRightY := y + squareSize - 1
					if bottomRightY < 0 || bottomRightY >= size {
						continue
					}
					bottomRightX := x + squareSize - 1 - offset
					if bottomRightX < 0 || bottomRightX >= size {
						continue
					}
					if forest[bottomRightY][bottomRightX] != '#' {
						continue
					}
					bottomLeftY := y + squareSize - 1 - offset
					if bottomLeftY < 0 || bottomLeftY >= size {
						continue
					}
					bottomLeftX := x
					if bottomLeftX < 0 || bottomLeftX >= size {
						continue
					}
					if forest[bottomLeftY][bottomLeftX] == '#' {
						answer++
					}
				}
			}
		}
	}
	fmt.Printf("answer = %d\n", answer)
}
