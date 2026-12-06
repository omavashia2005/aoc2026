package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func day1() {
	file, err := os.Open("inputs/day1.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()
	counts := make(map[int]int)

	sc := bufio.NewScanner(file)
	for sc.Scan() {
		num := sc.Text()
		n, e := strconv.Atoi(num)
		if e != nil {
			panic(e)
		}
		counts[n] += 1
	}

	buckets := make([][]uint64, 8)

	for key, value := range counts {
		buckets[value] = append(buckets[value], uint64(key))
	}

	var res uint64
	res = 1

	n := 0

	for i := 7; i >= 6; i-- {

		for _, bucket := range buckets[i] {
			res = res * bucket
			n += 1
			if n == 0 {
				break
			}
		}

		if n == 0 {
			break
		}
	}
	fmt.Println(res)
	res = 1
	n = 1

	for i := 1; i <= 2; i++ {

		for _, bucket := range buckets[i] {
			res = res * bucket
			n += 1
			if n == 0 {
				break
			}

		}
		if n == 0 {
			break
		}
	}
	fmt.Println(res)
}
