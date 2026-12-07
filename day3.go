package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func day3() {

	grid := makeGrid()
	numRows := len(grid[0])
	numCols := len(grid)
	fmt.Println(numRows, numCols)

}

func makeGrid() [][]string {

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

	return grid
}
