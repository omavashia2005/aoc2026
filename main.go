package main

import (
	"fmt"
	"os"
)

func main() {
	a := os.Args[1]
	fmt.Println(a)
	if a == "day1" {
		day1()
	} else if a == "day2" {
		day2()
	}
}
