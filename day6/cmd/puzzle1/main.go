package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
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
	edgeMiddles := findMiddles(g, orthogonals)
	answer := findMiddle(edgeMiddles)
	fmt.Printf("answer = %d\n", answer)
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

func findMiddles(g graph.Graph[int, int], orthogonals [][]int) []int {
	edgeMiddles := make([]int, len(orthogonals))
	for i := range len(orthogonals) {
		edgeMiddles[i] = orthogonals[i][len(orthogonals[i])/2]
	}
	middles := make([]int, len(pairs))
	for i := range len(pairs) {
		path, _ := graph.ShortestPath(g, edgeMiddles[pairs[i][0]], edgeMiddles[pairs[i][1]])
		middles[i] = path[len(path)/2]
	}
	return middles
}

func findMiddle(middles []int) int {
	m := make(map[int]int)
	for _, middle := range middles {
		m[middle]++
	}
	for k, v := range m {
		if v >= 2 {
			return k
		}
	}
	return 0
}
