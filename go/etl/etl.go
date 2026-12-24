package etl

import (
	"strings"
)

func Transform(in map[int][]string) map[string]int {
	//	what we have {1: ["A","B","C"]}
	//	what we want {a: 1}
	var out = map[string]int{}

	for k, v := range in {
		//v is ["A","B","C"]
		for _, char := range v {
			out[strings.ToLower(char)] = k

		}
	}
	return out
}
