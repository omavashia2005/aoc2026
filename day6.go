package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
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
		maxLevel := bfs(key, graph)
		diameter = max(diameter, maxLevel)
		if minMaxLevel > maxLevel {
			center = key
			minMaxLevel = maxLevel
		}
	}

	fmt.Println(center, diameter, len(graph))

	for key, value := range graph {
		if len(value) == 2 {
			fmt.Println(key)
		}
	}

	// coords := map[int][]int{
	// 	411:  []int{0, 0},
	// 	1206: []int{40, 0},
	// 	579:  []int{0, 40},
	// 	174:  []int{40, 40},
	// }



}

func bfs(node int, graph map[int][]int) int {

	visited := map[int]bool{
		node: true,
	}

	q := []int{node}
	order := []int{}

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
					visited[neighbor] = true
					q = append(q, neighbor)
				}
			}

		}

	}

	return maxLevel
}

func bfs2(source, target int, graph map[int][]int) []int {
	visited := map[int]bool{
		source: true,
	}

	q := []int{source}
	order := []int{source}
	parent := map[int]int{}

	for len(q) > 0 {

		levelSize := len(q)

		for range levelSize {
			curNode := q[0]
			q = q[1:]

			for _, neighbor := range graph[curNode] {
				if visited[neighbor] == false {
					visited[neighbor] = true
					q = append(q, neighbor)
					parent[neighbor] = curNode
					if neighbor == target {
						order := []int{target}

						for cur := target; cur != source; {
							cur = parent[cur]
							order = append(order, cur)
						}

						slices.Reverse(order)
						return order
					}
				}
			}

		}

	}

	return order

}

