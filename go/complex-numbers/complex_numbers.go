package complexnumbers

import "math"

// Define the Number type here.
// A **complex number** is expressed in the form `z = a + b * i`, where:
//
// - `a` is the **real part** (a real number),
//
// - `b` is the **imaginary part** (also a real number), and
//
// - `i` is the **imaginary unit** satisfying `i^2 = -1`.
//
// ## Operations on Complex Numbers
//

type Number struct {
	a, b float64
}

// ### Conjugate
//
// The conjugate of the complex number `z = a + b * i` is given by:
//
// ```text
// zc = a - b * i
// ```
func (n Number) Conjugate() Number {
	return Number{n.a, n.b * -1}
}

func (n Number) Real() float64 {
	return n.a
}

func (n Number) Imaginary() float64 {
	return n.b
}

// ### Addition
//
// The sum of two complex numbers `z1 = a + b * i` and `z2 = c + d * i` is computed by adding their real and imaginary parts separately:
//
// ```text
// z1 + z2 = (a + b * i) + (c + d * i)
//
//	= (a + c) + (b + d) * i
//
// ```
func (n1 Number) Add(n2 Number) Number {
	a := n1.Real() + n2.Real()
	b := n1.Imaginary() + n2.Imaginary()
	return Number{a, b}

}

// ### Subtraction
//
// The difference of two complex numbers is obtained by subtracting their respective parts:
//
// ```text
// z1 - z2 = (a + b * i) - (c + d * i)
//
//	= (a - c) + (b - d) * i
//
// ```
func (n1 Number) Subtract(n2 Number) Number {
	a := n1.Real() - n2.Real()
	b := n1.Imaginary() - n2.Imaginary()
	return Number{a, b}
}

// ### Multiplication
//
// The product of two complex numbers is defined as:
//
// ```text
// z1 * z2 = (a + b * i) * (c + d * i)
//         = (a * c - b * d) + (b * c + a * d) * i
// ```

func (n1 Number) Multiply(n2 Number) Number {
	a := n1.Real()*n2.Real() - n1.Imaginary()*n2.Imaginary()
	b := n1.Imaginary()*n2.Real() + n1.Real()*n2.Imaginary()

	return Number{a, b}
}

// ### Scalar Multiplication (Times)
//
// The product of a complex number `z = a + b * i` by a real number `factor` is defined as:
//
// ```text
// z * factor = (a + b * i) * factor
//
//	= (a * factor) + (b * factor) * i
//
// ```
func (n Number) Times(factor float64) Number {
	return Number{n.Real() * factor, n.Imaginary() * factor}
}

// ### Division
//
// The division of one complex number by another is given by:
//
// ```text
// z1 / z2 = z1 * (1 / z2)
//         = (a + b * i) / (c + d * i)
//         = (a * c + b * d) / (c^2 + d^2) + (b * c - a * d) / (c^2 + d^2) * i
// ```

func (n1 Number) Divide(n2 Number) Number {
	a := (n1.Real()*n2.Real() + n1.Imaginary()*n2.Imaginary()) / (n2.Real()*n2.Real() + n2.Imaginary()*n2.Imaginary())
	b := (n1.Imaginary()*n2.Real() - n1.Real()*n2.Imaginary()) / (n2.Real()*n2.Real() + n2.Imaginary()*n2.Imaginary())
	return Number{a, b}
}

// sqrt(a^2 + b^2)

func (n Number) Abs() float64 {
	return math.Sqrt(n.Real()*n.Real() + n.Imaginary()*n.Imaginary())
}

// ### Exponentiation
//
// Raising _e_ (the base of the natural logarithm) to a complex exponent can be expressed using Euler's formula:
//
// ```text
// e^(a + b * i) = e^a * e^(b * i)
//
//	= e^a * (cos(b) + i * sin(b))
//
// ```
func (n Number) Exp() Number {
	a := math.Exp(n.Real()) * math.Cos(n.Imaginary())
	b := math.Exp(n.Real()) * math.Sin(n.Imaginary())
	return Number{a, b}
}
