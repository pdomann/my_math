// Package math provides functions to perform math operations
package math

import "golang.org/x/exp/constraints"

type Number interface {
	constraints.Integer | constraints.Float
}

// Adds two Numbers that are either Integer or Float from the constraints mod
//
// See adding numbers at [MathIsFun-Addition].
// [MathIsFun-Addition]: https://www.mathisfun.com/numbers/addition.html
func Add[T Number](a, b T) T {
	return a + b
}
