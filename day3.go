package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func day3() {

	file, err := os.Open("inputs/day3.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	sc := bufio.NewScanner(file)

	var scanned string
	var grid [][]string
	var row []string

	for sc.Scan() {
		scanned = sc.Text()
		row = strings.Split(scanned, "")
		grid = append(grid, row)
	}

	var trees [][]int

	gridRows := len(grid)
	gridCols := len(grid[0])

	for i := range gridRows {
		for j := range gridCols {
			if grid[i][j] == "#" {
				trees = append(trees, []int{i, j})
			}
		}
	}

	partOne := 0

	for i := 0; i < len(trees); i++ {
		for k := i + 1; k < len(trees)-1; k++ {

			if trees[k][0] == trees[i][0] {
				yDistance := trees[k][1] - trees[i][1]
				if yDistance < 0 {
					yDistance = -1 * yDistance
				}

				if trees[i][0]+yDistance < gridRows && trees[i][1] < gridCols && trees[k][1] < gridCols {

					if grid[trees[i][0]+yDistance][trees[i][1]] == "#" && grid[trees[i][0]+yDistance][trees[k][1]] == "#" {
						partOne += 1
					}

				}

			}
		}
	}

	fmt.Println("PART 1: ", partOne)

}
