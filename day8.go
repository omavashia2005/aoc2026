package main

import (
	"fmt"
	"math"
)

func day8() {

	seed := "nhvfdcbj"
	start := 1241 + 100000000000000 // part 2
	length := 16

	s := []string{}

	for _, c := range seed {
		s = append(s, string(c))
	}

	i := start
	n := 0

	for n < length {
		for i > len(seed) {

			d := i - len(seed)
			k := int(math.Sqrt(float64(2 * d)))

			for k*(k-1)/2 < d {
				k++
			}

			for k*(k-1)/2 >= d {
				k--
			}

			offset := d - k*(k-1)/2 - 1

			i = 2*k - 1 - offset
		}

		fmt.Print(s[i-1])

		n++
		i = start + n
	}

}
