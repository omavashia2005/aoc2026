package main

import (
	"bufio"
	"fmt"
	"os"
)

func day4() {

	file, err := os.Open("inputs/day4.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	sc := bufio.NewScanner(file)

	scanned := ""
	s := ""

	total := 0
	for sc.Scan() {
		scanned = sc.Text()
		total += checkInstLength(scanned)
		s += scanned
		
	}

	fmt.Println("TOTAL: ", total)

	p2 := checkInstLength(s)
	fmt.Println(p2)
}

func checkInstLength(barcode string) int {

	instLength := 1
	for {
		if checkMatch(instLength, barcode) {
			return instLength
		}
		instLength += 1
	}

}

func checkMatch(instLength int, barcode string) bool {

	var instruction []string
	for _ = range instLength {
		instruction = append(instruction, "?")
	}

	for i, bar := range barcode {

		// if the code and instruction are equal OR the code is "?",
		// we can just move ahead
		if string(bar) == instruction[i%instLength] {
			continue
		}
		if string(bar) == "?" {
			continue
		}
		// instruction is unknown (?), then put the known color there
		if instruction[i%instLength] == "?" {
			instruction[i%instLength] = string(bar)
			continue
		}
		return false
	}
	return true
}

