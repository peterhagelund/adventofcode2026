package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/mat"
)

var (
	isAt      = regexp.MustCompile(`at (\d+),(\d+)`)
	isFrom    = regexp.MustCompile(`(\+\d+|\-\d+),(\+\d+|\-\d+) from ([A-Z]+)`)
	isBetween = regexp.MustCompile(`between ([A-Z]+) and ([A-Z]+)`)
)

type at struct {
	X string
	x int
	y int
}

type from struct {
	X      string
	deltaX int
	deltaY int
	Y      string
}

type between struct {
	X string
	Y string
	Z string
}

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	ats := make([]at, 0)
	froms := make([]from, 0)
	betweens := make([]between, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := scanner.Text()
		parts := strings.SplitN(text, " is ", 2)
		match := isAt.FindStringSubmatch(parts[1])
		if len(match) > 0 {
			x, _ := strconv.Atoi(match[1])
			y, _ := strconv.Atoi(match[2])
			ats = append(ats, at{X: parts[0], x: x, y: y})
			continue
		}
		match = isFrom.FindStringSubmatch(parts[1])
		if len(match) > 0 {
			x, _ := strconv.Atoi(match[1])
			y, _ := strconv.Atoi(match[2])
			froms = append(froms, from{X: parts[0], deltaX: x, deltaY: y, Y: match[3]})
			continue
		}
		match = isBetween.FindStringSubmatch(parts[1])
		if len(match) > 0 {
			betweens = append(betweens, between{X: parts[0], Y: match[1], Z: match[2]})
			continue
		}
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	fmt.Println(len(ats))
	fmt.Println(len(froms))
	fmt.Println(len(betweens))
	x, y := solve(ats, froms, betweens)
	fmt.Printf("answer = %d, %d\n", x, y)
}

func solve(ats []at, froms []from, betweens []between) (int, int) {
	vars := make(map[string]bool)
	for _, at := range ats {
		vars[at.X] = true
	}
	for _, from := range froms {
		vars[from.X] = true
		vars[from.Y] = true
	}
	for _, between := range betweens {
		vars[between.X] = true
		vars[between.Y] = true
		vars[between.Z] = true
	}
	var_index := make(map[string]int)
	index := 0
	for name := range maps.Keys(vars) {
		var_index[name] = index
		index++
	}
	height := len(ats) + len(froms) + len(betweens)
	width := len(vars)
	fmt.Println(height, width)
	A := mat.NewDense(height, width, nil)
	B := mat.NewDense(height, 2, nil)
	row := 0
	for _, at := range ats {
		A.Set(row, var_index[at.X], 1)
		B.Set(row, 0, float64(at.x))
		B.Set(row, 1, float64(at.y))
		row++
	}
	for _, from := range froms {
		A.Set(row, var_index[from.X], 1)
		A.Set(row, var_index[from.Y], -1)
		B.Set(row, 0, float64(from.deltaX))
		B.Set(row, 1, float64(from.deltaY))
		row++
	}
	for _, between := range betweens {
		A.Set(row, var_index[between.X], -2)
		A.Set(row, var_index[between.Y], 1)
		A.Set(row, var_index[between.Z], 1)
		row++
	}
	var X mat.Dense
	err := X.Solve(A, B)
	if err != nil {
		log.Fatal(err)
	}
	x := int(math.Round(X.At(var_index["X"], 0)))
	y := int(math.Round(X.At(var_index["X"], 1)))
	return x, y
}
