package main

import (
	"fmt"
	// "slices"
	"strings"
)

func day8() {

	seed := "nhvfdcbj"
	start := 1241
	length := 16

	s := []string{}

	for _, c := range seed {
		s = append(s, string(c))
	}

	t := s
	i := 0

	for len(t) <= start+length {
		m := s[i : 2*i+1]
		for j := len(m) - 1; j >= 0; j-- {
			k := m[j]
			t = append(t, k)
		}

		i += 1
		s = t
	}

	res := strings.Join(t, "")
	fmt.Println("*****")
	fmt.Println(res[start-1 : start+length-1])

}
