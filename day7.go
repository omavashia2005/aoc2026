package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func day7() {

	file, err := os.Open("inputs/day7.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	sc := bufio.NewScanner(file)
	graph := map[string][]string{}

	for sc.Scan() {
		s := sc.Text()

		fields := strings.Fields(s)
		field := fields[0]

		if fields[2] == "between" {
			graph[field] = []string{
				"between",
				fields[3],
				fields[5],
			}

		} else if fields[2] == "at" {
			coords := strings.Split(fields[3], ",")

			graph[field] = []string{
				"at",
				coords[0],
				coords[1],
			}

		} else if fields[3] == "from" {
			graph[field] = []string{
				fields[2],
				"from",
				fields[4],
			}
		}
	}

	x, y := search("SHOVEL", graph)
	fmt.Println(x, y)

	// turn the whole graph into a system of equations

}

func search(node string, graph map[string][]string) (int, int) {

	location := graph[node]

	if location[0] == "at" {
		x, _ := strconv.Atoi(location[1])
		y, _ := strconv.Atoi(location[2])
		return x, y
	} else if location[0] == "between" {
		node1 := location[1]
		node2 := location[2]

		x1, y1 := search(node1, graph)
		x2, y2 := search(node2, graph)

		return (x1 + x2) / 2, (y1 + y2) / 2
	} else {

		from := location[2]
		s := strings.Split(location[0], ",")
		x, _ := strconv.Atoi(s[0])
		y, _ := strconv.Atoi(s[1])

		fromX, fromY := search(from, graph)

		return fromX + x, fromY + y
	}
}
