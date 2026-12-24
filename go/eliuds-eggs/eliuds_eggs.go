package eliudseggs

import (
	"strconv"
)

// The position information encoding is calculated as follows:
//
// Scan the potential egg-laying spots and mark down a 1 for an existing egg or a 0 for an empty spot.
// Convert the number from binary to decimal.
// Show the result on the display.
func EggCount(displayValue int) int {
	valueToBinary := string(strconv.FormatInt(int64(displayValue), 2))
	count := 0
	for i := range len(valueToBinary) {

		if valueToBinary[i] == '1' {
			count++
		}
	}
	return count
}
