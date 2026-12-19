package anagram

import (
	"slices"
	"strings"
	"unicode"
)

func Detect(subject string, candidates []string) []string {
	values := []string{}
	for _, candidate := range candidates {
		if strings.ToLower(subject) == strings.ToLower(candidate) {
			continue
		}
		word := candidate
		//I did a mistake here many times.
		//Strings are immutable, this means that i cannot sort and modify a string directly.
		candidateToRune := []rune(candidate)
		subjectToRune := []rune(subject)
		//I did another mistkae here.
		//I didn't consider that c and C have differeent values so sort is different
		for i, r := range candidateToRune {
			candidateToRune[i] = unicode.ToLower(r)
		}

		for i, r := range subjectToRune {
			subjectToRune[i] = unicode.ToLower(r)
		}

		slices.Sort(candidateToRune)
		slices.Sort(subjectToRune)

		subject = strings.ToLower(string(subjectToRune))
		candidate = strings.ToLower(string(candidateToRune))
		//candidate is the byte list of the word, sorted
		//word is the actual word

		isAcronym := strings.EqualFold(
			subject,
			candidate,
		)
		if isAcronym {
			values = append(values, word)
		}
	}
	return values
}
