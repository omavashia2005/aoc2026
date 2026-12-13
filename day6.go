package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func day6() {

	file, err := os.Open("inputs/day6.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	sc := bufio.NewScanner(file)
	graph := map[int][]int{}

	for sc.Scan() {
		s := sc.Text()

		// go forward until you find a "-"
		// s1: upto "-"
		s1 := ""
		s2 := ""
		i := strings.Index(s, "-")
		s1 = s[:i]
		num1, _ := strconv.Atoi(s1)

		// num2: upto end of s OR first "," whichever comes first
		if !strings.Contains(s, ",") {
			s2 = s[i+1:]
			num2, _ := strconv.Atoi(s2)
			graph[num1] = append(graph[num1], num2)
			graph[num2] = append(graph[num2], num1)
		} else {
			j := strings.Index(s, ",")
			s2 = s[i+1 : j]
			num2, _ := strconv.Atoi(s2)
			graph[num1] = append(graph[num1], num2)
			graph[num2] = append(graph[num2], num1)
			rest := strings.SplitSeq(s[j+1:], ",")
			for r := range rest {
				n, _ := strconv.Atoi(r)
				graph[num1] = append(graph[num1], n)
				graph[n] = append(graph[n], num1)
			}
		}

	}

	minMaxLevel := 10000000
	diameter := -1
	center := 0
	for key, _ := range graph {
		maxLevel, _ := bfs(key, graph)
		diameter = max(diameter, maxLevel)
		if minMaxLevel > maxLevel {
			center = key
			minMaxLevel = maxLevel
		}
	}

	fmt.Println("PART ONE:", center)

	// run bfs from 411 and 1206 and record distances
	coords := map[int][]int{
		411:  {0, 0},
		1206: {40, 0},
		579:  {0, 40},
		174:  {40, 40},
	}

	_, d1 := bfs(411, graph)
	_, d2 := bfs(1206, graph)

	for node := range graph {
		x := (d1[node] - d2[node] + 40) / 2
		y := d1[node] - x

		coords[node] = []int{x, y}
	}
	for _, id := range []int{1, 2, 3, 2026} {
		fmt.Println(id, d1[id], d2[id], coords[id])
	}

	// test and apply rotation and transformations

	orientations := [][]int{
		{
			1, 1,
		},
		{
			-1, 1,
		},
		{
			-1, -1,
		},
		{
			1, -1,
		},
	}

	for i := 0; i < 8; i++ {
		o := orientations[i%4]

		transform := func(node int) (int, int) {
			x, y := coords[node][0], coords[node][1]

			if i >= 4 {
				x, y = y, x
			}

			return o[0] * x, o[1] * y
		}

		x1, y1 := transform(1)
		x2, y2 := transform(2)
		x3, y3 := transform(3)

		dx := 47 - x1
		dy := 30 - y1

		if x2+dx == 29 && y2+dy == 59 && x3+dx == 56 && y3+dy == 35 {

			x, y := transform(2026)
			fmt.Println(x+dx, y+dy)
			coords[2026] = []int{x + dx, y + dy}
			break
		}

	}

}

func bfs(node int, graph map[int][]int) (int, map[int]int) {

	visited := map[int]bool{
		node: true,
	}

	q := []int{node}
	order := []int{}
	distances := map[int]int{node: 0}

	maxLevel := -1

	for len(q) > 0 {

		levelSize := len(q)
		maxLevel++

		for range levelSize {
			curNode := q[0]
			order = append(order, curNode)
			q = q[1:]

			for _, neighbor := range graph[curNode] {
				if visited[neighbor] == false {
					distances[neighbor] = distances[curNode] + 1
					visited[neighbor] = true
					q = append(q, neighbor)
				}
			}

		}

	}

	return maxLevel, distances
}
