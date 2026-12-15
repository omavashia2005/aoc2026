package main

import (
	"fmt"
	"os"
)

func main() {
	a := os.Args[1]
	fmt.Println("Now running solution for:", a)
	fmt.Println("******************************")

	switch a {
	case "day1":
		day1()
	case "day2":
		day2()
	case "day3":
		day3()
	case "day4":
		day4()
	case "day5":
		day5()
	case "day6":
		day6()
	case "day7":
		day7()
	case "day8":
		day8()
	default:

	}
}
