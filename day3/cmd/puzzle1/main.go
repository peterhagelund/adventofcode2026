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
				if forest[y][x] != '#' {
					continue
				}
				if forest[y][x+squareSize-1] != '#' {
					continue
				}
				if forest[y+squareSize-1][x] != '#' {
					continue
				}
				if forest[y+squareSize-1][x+squareSize-1] == '#' {
					answer++
				}
			}
		}
	}
	fmt.Printf("answer = %d\n", answer)
}
