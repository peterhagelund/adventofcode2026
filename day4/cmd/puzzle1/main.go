package main

import (
	"bufio"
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
	for scanner.Scan() {
		barcode := scanner.Text()
		// TODO
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
}
