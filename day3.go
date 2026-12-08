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

				expectedRow := trees[i][0] + yDistance
				iExpectedCol := trees[i][1]
				kExpctedCol := trees[k][1]

				if expectedRow < gridRows && iExpectedCol < gridCols && kExpctedCol < gridCols {

					if grid[expectedRow][iExpectedCol] == "#" && grid[expectedRow][kExpctedCol] == "#" {
						partOne += 1
					}

				}

			}
		}
	}
	fmt.Println("PART 1: ", partOne)

	partTwo := 0

	for i := 0; i < len(trees); i++ {
		for k := i + 1; k < len(trees); k++ {

			x1 := trees[i][0]
			y1 := trees[i][1]
			x2 := trees[k][0]
			y2 := trees[k][1]

			delX := x2 - x1
			delY := y2 - y1

			x3 := x1 + (-delY)
			y3 := delX + y1
			x4 := -delY + x2
			y4 := delX + y2

			if x3 >= 0 && x4 >= 0 && y3 >= 0 && y4 >= 0 {
				if x3 < gridRows && y3 < gridCols && x4 < gridRows && y4 < gridCols {

					if grid[x3][y3] == "#" && grid[x4][y4] == "#" {
						partTwo += 1
					}

				}

			}

			x3 = delY + x1
			y3 = -delX + y1
			x4 = delY + x2
			y4 = -delX + y2

			if x3 >= 0 && x4 >= 0 && y3 >= 0 && y4 >= 0 {
				if x3 < gridRows && y3 < gridCols && x4 < gridRows && y4 < gridCols {

					if grid[x3][y3] == "#" && grid[x4][y4] == "#" {
						partTwo += 1
					}

				}

			}
		}
	}

	fmt.Println(partTwo/4)

}
