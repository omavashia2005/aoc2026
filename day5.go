package main

import (
	"fmt"
	"strconv"
	"strings"
)

var BUTTONS = []string{"[*6]", "[1->9]", "[9]", "[3]", "[0->4]", "[oct]", "[bksp]", "[/3]", "[*5]"}

func day5() {

	nums := someFunc("0", "[]", -0)

	sum := 0
	seen := make(map[int]int)

	for _, num := range nums {
		n, _ := strconv.Atoi(num)
		if seen[n] > 0 {
			continue
		}
		seen[n] += 1
		sum += n
	}

	fmt.Println("part 1:", sum)

}

func someFunc(res, button string, depth int) []string {

	switch button {
	case "[*6]":
		resInt, _ := strconv.Atoi(res)
		t := strconv.Itoa(resInt * 6)
		if len(t) < 4 {
			res = strconv.Itoa(resInt * 6)
		}
	case "[1->9]":
		res = strings.ReplaceAll(res, "1", "9")
	case "[9]":
		if res == "0" {
			res = "9"
		} else if len(res) < 4 {
			res += "9"
		}

	case "[3]":
		if res == "0" {
			res = "3"
		} else if len(res) < 4 {
			res += "3"
		}

	case "[0->4]":
		res = strings.ReplaceAll(res, "0", "4")
	case "[oct]":
		resInt, _ := strconv.Atoi(res)
		t := strconv.FormatInt(int64(resInt), 8)
		if len(t) < 4 {
			res = strconv.FormatInt(int64(resInt), 8)
		}

	case "[bksp]":
		if len(res) >= 2 {
			res = res[:len(res)-1]
		} else {
			res = res[:0]
		}
	case "[/3]":
		resInt, _ := strconv.Atoi(res)
		res = strconv.Itoa(resInt / 3)
	case "[*5]":
		resInt, _ := strconv.Atoi(res)
		t := strconv.Itoa(resInt * 5)
		if len(t) < 4 {
			res = strconv.Itoa(resInt * 5)
		}

	default:

	}

	// if depth == 3 {
	// 	return []string{res}
	// }

	var nums []string

	for _, b := range BUTTONS {
		r := someFunc(res, b, depth+1)
		a, _ := strconv.Atoi(r[0])
		if a != 0 {
			nums = append(r, nums...)
		}
	}

	return nums
}
