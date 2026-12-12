package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/dominikbraun/graph"
)

var pairs = [][]int{
	{0, 1},
	{0, 2},
	{0, 3},
	{1, 2},
	{1, 3},
	{2, 3},
}

func main() {
	file, err := os.Open("puzzle_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	g := graph.New(graph.IntHash)
	for scanner.Scan() {
		text := scanner.Text()
		parts := strings.Split(text, "-")
		source, err := strconv.Atoi(parts[0])
		if err != nil {
			log.Fatal(err)
		}
		g.AddVertex(source)
		for part := range strings.SplitSeq(parts[1], ",") {
			target, err := strconv.Atoi(part)
			if err != nil {
				log.Fatal(err)
			}
			g.AddVertex(target)
			g.AddEdge(source, target)
		}
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}
	corners := findCorners(g)
	orthogonals := findOrthogonals(g, corners)
	x, y := findOrientation(g, orthogonals)
	fmt.Printf("answer = %d, %d\n", x, y)
}

func findCorners(g graph.Graph[int, int]) []int {
	corners := make([]int, 0)
	adjacencyMap, _ := g.AdjacencyMap()
	for k, v := range adjacencyMap {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}
	return corners
}

func findOrthogonals(g graph.Graph[int, int], corners []int) [][]int {
	paths := make([][]int, len(pairs))
	orthogoals := make([][]int, 0)
	ol := math.MaxInt
	for i := range len(pairs) {
		path, _ := graph.ShortestPath(g, corners[pairs[i][0]], corners[pairs[i][1]])
		if len(path) < ol {
			ol = len(path)
		}
		paths[i] = path
	}
	for _, path := range paths {
		if len(path) == ol {
			orthogoals = append(orthogoals, path)
		}
	}
	return orthogoals
}

func findOrientation(g graph.Graph[int, int], orthogonals [][]int) (int, int) {
	l := len(orthogonals[0])
	var coordinates [][]int
	coordinates = [][]int{
		{47, 30},
		{29, 59},
		{56, 35},
	}
	for i := range len(orthogonals) {
		edge1 := make([]int, l)
		copy(edge1, orthogonals[i])
		for j := range 2 {
			if j == 1 {
				slices.Reverse(edge1)
			}
			edge2 := make([]int, l)
			opposingEdge := findOpposingEdge(orthogonals, edge1)
			copy(edge2, opposingEdge)
			path, _ := graph.ShortestPath(g, edge1[0], edge2[0])
			if len(path) != l {
				slices.Reverse(edge2)
			}
			grid := buildGrid(g, edge1, edge2)
			deltaX := math.MaxInt
			deltaY := math.MaxInt
			found := true
			for k := range len(coordinates) {
				x, y := coordinatesOf(grid, k+1)
				if deltaX == math.MaxInt {
					deltaX = x - coordinates[k][0]
					deltaY = y - coordinates[k][1]
				} else {
					if deltaX != x-coordinates[k][0] || deltaY != y-coordinates[k][1] {
						found = false
						break
					}
				}
			}
			if !found {
				continue
			}
			x, y := coordinatesOf(grid, 2026)
			x -= deltaX
			y -= deltaY
			return x, y
		}
	}
	return -1, -1
}

func findOpposingEdge(orthogonals [][]int, edge1 []int) []int {
	l := len(orthogonals[0])
	for i := range len(orthogonals) {
		if orthogonals[i][0] == edge1[0] || orthogonals[i][0] == edge1[l-1] {
			continue
		}
		if orthogonals[i][l-1] == edge1[0] || orthogonals[i][l-1] == edge1[l-1] {
			continue
		}
		return orthogonals[i]
	}
	return nil
}

func buildGrid(g graph.Graph[int, int], edge1, edge2 []int) [][]int {
	grid := make([][]int, 0)
	for i := range len(edge1) {
		path, _ := graph.ShortestPath(g, edge1[i], edge2[i])
		grid = append(grid, path)
	}
	return grid
}

func coordinatesOf(grid [][]int, vertex int) (int, int) {
	for y := range len(grid) {
		for x := range len(grid[y]) {
			if grid[y][x] == vertex {
				return x, y
			}
		}
	}
	return -1, -1
}
