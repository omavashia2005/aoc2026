package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func day2() {
	file, err := os.Open("inputs/day2.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	sc := bufio.NewScanner(file)
	var program []string

	for sc.Scan() {
		program = append(program, sc.Text())
	}

	p := strings.Split(program[0], "")

	colors := map[string]int{
		"r": 1,
		"o": 2,
		"y": 3,
		"g": 4,
		"b": 5,
		"v": 6,
	}

	cur := colors["r"]
	distance := 0
	counter := map[string]int{}

	for _, m := range p {
		counter[m] += 1
		incoming := colors[m]
		if incoming == cur {
			distance += 6
		} else if incoming > cur {
			distance += incoming - cur
			cur = incoming
		} else {
			distance += 6 - cur + incoming
			cur = incoming
		}
	}

	fmt.Println("Part 1:", distance)

	maxDistance := 0
	cols := []string{"r", "v", "b", "g", "y", "o"}
	curColor := "r"

	for i := range 6{

		if counter[curColor] > 0 {
			maxDistance += counter[curColor] * 6
			counter[curColor] = 0
		}

		for j := i + 1; j < 6; j++ {
			incoming := cols[j]

			if counter[incoming] > 0 {

				if colors[incoming] > colors[curColor] {
					maxDistance += colors[incoming] - colors[curColor]

				} else {

					maxDistance += 6 - colors[curColor] + colors[incoming]
				}
				counter[incoming] -= 1
				curColor = incoming

				break
			}
		}

	}

	fmt.Println("Part 2:", maxDistance)
}
