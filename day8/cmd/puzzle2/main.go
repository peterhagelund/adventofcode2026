package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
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
	var startPos int64 = 100000000000000
	startPos += int64(start)
	var password []byte
	for i := int64(0); i < int64(length); i++ {
		targetIdx := (startPos - 1) + i
		password = append(password, traceChar(seed, length, targetIdx))
	}
	fmt.Printf("answer = '%s'\n", string(password))
}

func traceChar(seed string, length int, targetIdx int64) byte {
	seedLen := int64(len(seed))
	for targetIdx >= seedLen {
		added := targetIdx - seedLen
		k := int64((1 + math.Sqrt(float64(1+int64(length)*added))) / 2)
		for k*(k-1)/2 > added {
			k--
		}
		for (k+1)*k/2 <= added {
			k++
		}
		blockStart := seedLen + k*(k-1)/2
		offset := targetIdx - blockStart
		targetIdx = (2*k - 2) - offset
	}
	return seed[targetIdx]
}
