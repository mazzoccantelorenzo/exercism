package isogram

import (
	"sort"
	"strings"
)

func IsIsogram(word string) bool {
	var chars []string
	//hyphens and spaces are allowed, so we dont check them
	word = strings.ReplaceAll(word, " ", "")
	word = strings.ReplaceAll(word, "-", "")

	for i := range len(word) {
		chars = append(chars, strings.ToLower(string(word[i])))
	}

	sort.Strings(chars)

	for y := range len(chars) - 1 {
		if chars[y] == chars[y+1] {

			return false
		}
	}
	return true

}
