package hamming

import "fmt"

// We read DNA using the letters C, A, G and T. Two strands might look like this:
//
// GAGCCTACTAACGGGAT
// CATCGTAATGACGGCCT
// ^ ^ ^  ^ ^    ^^
// They have 7 differences, and therefore the Hamming distance is 7.

func Distance(a, b string) (int, error) {

	if len(a) != len(b) {
		return 0, fmt.Errorf("dna don't corrispond")
	}
	sum := 0
	for i := range len(a) {
		if a[i] != b[i] {
			sum++
		}
	}

	return sum, nil
}
