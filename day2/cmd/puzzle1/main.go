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
	scanner.Scan()
	program := scanner.Text()
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	waypoints := []rune("roygbv")
	index := 0
	answer := 0
	// program := "vvvvvv"
	for _, r := range program {
		for {
			index++
			answer++
			if index == 6 {
				index = 0
			}
			if waypoints[index] == r {
				break
			}
		}
	}
	fmt.Printf("answer = %d\n", answer)
}
