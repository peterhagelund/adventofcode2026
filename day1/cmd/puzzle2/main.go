package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
)

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	counts := make([]int, 1000)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		counts[id]++
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	for i := range 1000 {
		if counts[i] == 0 {
			counts[i] = math.MaxInt
		}
	}
	answer := 1
	for _ = range 3 {
		max := slices.Min(counts)
		id := slices.Index(counts, max)
		answer *= id
		counts[id] = math.MaxInt
	}
	fmt.Printf("answer = %d\n", answer)
}
