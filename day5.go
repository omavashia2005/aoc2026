package main

import (
	"fmt"
	"os"
	"bufio"
)

func day5() {

	file, err := os.Open("inputs/day5.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	sc := bufio.NewScanner(file)

	scanned := ""
	var buttons []string

	for sc.Scan() {
		scanned = sc.Text()
		buttons = append(buttons, scanned)
	}

	fmt.Println(buttons)
}
