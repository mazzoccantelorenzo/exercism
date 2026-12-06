// This is a "stub" file.  It's a little start on your solution.
// It's not a complete solution though; you have to write some code.

// Package acronym should have a package comment that summarizes what it's about.
// https://golang.org/doc/effective_go.html#commentary
package acronym

import (
	"regexp"
	"strings"
	"unicode"
)

// Abbreviate should have a comment documenting it.
func Abbreviate(s string) string {
	s = regexp.MustCompile(`[_,.']`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`[-]`).ReplaceAllString(s, " ")
	acrn := ""
	listOfStrings := strings.Fields(s)
	for _, value := range listOfStrings {
		acrn = acrn + string(unicode.ToUpper(rune(value[0])))
	}

	return acrn
}
