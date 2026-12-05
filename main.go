package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	// "slices"
	// "sort"
	//
	// "github.com/go-playground/validator/v10/translations/fr"
)

func main() {
	file, err := os.Open("input.txt")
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

	for i := 7; i >= 6; i-- {

		for _, bucket := range buckets[i]{
			res = res * bucket
		}
	}
	fmt.Println(res)
	res = 1

	for i := 1; i<=2; i++{

		for _, bucket := range buckets[i]{
			fmt.Println(bucket)
			res = res * bucket
		}
	}
	fmt.Println(res)

}
