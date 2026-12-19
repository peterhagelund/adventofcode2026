package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var seed string
	var start int
	var length int
	for scanner.Scan() {
		text := scanner.Text()
		parts := strings.Split(text, ":")
		switch parts[0] {
		case "Seed":
			seed = strings.Trim(parts[1], " ")
		case "Password start":
			start, _ = strconv.Atoi(strings.Trim(parts[1], " "))
		case "Password length":
			length, _ = strconv.Atoi(strings.Trim(parts[1], " "))
		}
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	minLength := start + length - 1
	str := []rune(seed)
	n := 1
	for len(str) < minLength {
		letters := make([]rune, n)
		copy(letters, str[n-1:2*n-1])
		slices.Reverse(letters)
		str = append(str, letters...)
		n++
	}
	password := string(str[start-1 : start+length-1])
	fmt.Printf("answer = '%s'\n", password)
}
