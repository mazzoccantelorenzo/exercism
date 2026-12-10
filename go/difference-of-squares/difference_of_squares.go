package differenceofsquares

// The square of the sum of the first ten natural numbers is (1 + 2 + ... + 10)² = 55² = 3025.
func SquareOfSum(n int) int {
	sum := 0
	for value := range n + 1 { // value is 0 and goes until 10 included
		if value != 0 {
			sum = sum + value // sum = 0 + 1 -> 1 + 2 -> 3 + 3 -> 6 + 4 -> 10 + 5 -> 15 + 6 -> 21 + 7 -> 28 + 8 -> 36 + 9 -> 45 + 10 -> 55
		}
	}
	return sum * sum
}

// The sum of the squares of the first ten natural numbers is 1² + 2² + ... + 10² = 385.
func SumOfSquares(n int) int {
	sum := 0
	for value := range n + 1 {
		if value != 0 {
			sum = sum + value*value
		}
	}

	return sum
}

func Difference(n int) int {
	return SquareOfSum(n) - SumOfSquares(n)
}
