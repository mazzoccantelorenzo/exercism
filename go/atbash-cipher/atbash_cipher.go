package atbashcipher

import (
	"strings"
	"unicode"
)

// ```text
// Plain:  abcdefghijklmnopqrstuvwxyz
// Cipher: zyxwvutsrqponmlkjihgfedcba
// ```

func Atbash(s string) string {
	adapter := map[rune]rune{}

	var cypher string
	cypher = "zyxwvutsrqponmlkjihgfedcba"
	alphabet := "abcdefghijklmnopqrstuvwxyz"
	s2 := strings.ToLower(s)
	s3 := strings.ReplaceAll(s2, " ", "")
	//This builds the map
	for i, v := range alphabet {
		adapter[rune(v)] = rune(cypher[i])
	}
	var newString []byte

	i := 0
	for _, v := range s3 {
		if string(v) == "\n" || unicode.IsPunct(v) {
			continue
		}

		if i != 0 && i%5 == 0 {
			newString = append(newString, ' ')
		}
		if unicode.IsNumber(v) {
			newString = append(newString, byte(v))
		} else {

			newString = append(newString, byte(adapter[(v)]))
		}
		i++
	}
	return string(newString)
}
