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
	center := 0
	for key, _ := range graph {
		maxLevel := bfs(key, graph)
		if minMaxLevel > maxLevel {
			center = key
			minMaxLevel = maxLevel
		}
	}

	fmt.Println(center)

}

func bfs(node int, graph map[int][]int) int {

	visited := map[int]bool{
		node: true,
	}

	q := []int{node}

	maxLevel := -1

	for len(q) > 0 {

		levelSize := len(q)
		maxLevel++

		for range levelSize {
			curNode := q[0]
			q = q[1:]

			for _, neighbor := range graph[curNode] {
				if visited[neighbor] == false {
					visited[neighbor] = true
					q = append(q, neighbor)
				}
			}

		}

	}

	return maxLevel
}
