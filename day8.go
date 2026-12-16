package main

import (
	"fmt"
	"math"
	"strings"
)

func day8() {

	buildString := func(seed string, start, length int) []string {
		i := start
		n := 0

		s := []string{}

		for _, c := range seed {
			s = append(s, string(c))
		}

		res := []string{}

		for n < length {
			for i > len(seed) {

				d := i - len(seed)

				k := int(math.Sqrt(float64(2 * d)))

				for k*(k+1)/2 < d {
					k++
				}

				offset := d - k*(k-1)/2 - 1

				i = 2*k - 1 - offset
			}

			res = append(res, s[i-1])

			n++
			i = start + n
		}
		return res
	}

	seed := "nhvfdcbj"
	part1 := buildString(seed, 1241, 16)
	fmt.Println(strings.Join(part1, ""))

	part2 := buildString(seed, 1241+100000000000000, 16)
	fmt.Println(strings.Join(part2, ""))
}
