package gomathx

import "errors"

// Add returns the sum of two integers.
func Add(a, b int) int {
	return a + b
}

// Subtract returns the difference between two integers.
func Subtract(a, b int) int {
	return a - b
}

// Multiply returns the product of two integers.
func Multiply(a, b int) int {
	return a * b
}

// Divide returns the quotient of two numbers.
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}

	return a / b, nil
}

// Square returns the square of an integer.
func Square(n int) int {
	return n * n
}

// IsPrime reports whether a number is prime.
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}

	for i := 2; i <= n/i; i++ {
		if n%i == 0 {
			return false
		}
	}

	return true
}

// Max returns the larger of two integers.
func Max(a, b int) int {
	if a > b {
		return a
	}

	return b
}

// Min returns the smaller of two integers.
func Min(a, b int) int {
	if a < b {
		return a
	}

	return b
}

// Cube returns the cube of an integer.
func Cube(n int) int {
	return n * n * n
}

// IsEven reports whether an integer is even.
func IsEven(n int) bool {
	return n%2 == 0
}

// IsOdd reports whether an integer is odd.
func IsOdd(n int) bool {
	return n%2 != 0
}

// Average returns the average of two numbers.
func Average(a, b float64) float64 {
	return a/2 + b/2
}
