package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func day4() {

	file, err := os.Open("inputs/day4.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	sc := bufio.NewScanner(file)

	var barcodes [][]string
	scanned := ""

	for sc.Scan() {
		scanned = sc.Text()
		barcodes = append(barcodes, strings.Split(scanned, ""))
	}

	total := 0
	for _, barcode := range barcodes {
		total += checkInstLength(barcode)
	}
	fmt.Println("TOTAL: ", total)
}

func checkInstLength(barcode []string) int {

	instLength := 1
	for {
		if checkMatch(instLength, barcode) {
			return instLength
		}
		instLength += 1
	}

}

func checkMatch(instLength int, barcode []string) bool {

	var instruction []string
	for _ = range instLength {
		instruction = append(instruction, "?")
	}

	for i, bar := range barcode {

		// if the code and instruction are equal OR the code is "?",
		// we can just move ahead
		if bar == instruction[i%instLength] {
			continue
		}
		if bar == "?" {
			continue
		}
		// instruction is unknown (?), then put the known color there
		if instruction[i%instLength] == "?" {
			instruction[i%instLength] = bar
			continue
		}
		return false
	}
	return true
}

