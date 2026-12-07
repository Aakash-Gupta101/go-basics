package calc

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrDivideByZero = errors.New("divide by zero")

type InputError struct {
	Value  string
	Reason string
}

func (e *InputError) Error() string {
	return fmt.Sprintf("invalid input %q: %s", e.Value, e.Reason)
}

func Add(a, b float64) float64 {
	return a + b
}

func Sub(a, b float64) float64 {
	return a - b
}

func Mul(a, b float64) float64 {
	return a * b
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("calc: %g / %g: %w", a, b, ErrDivideByZero)
	}
	return a / b, nil
}

func Eval(left, op, right string) (float64, error) {
	a, err := parseNumber(left)
	if err != nil {
		return 0, err
	}
	b, err := parseNumber(right)
	if err != nil {
		return 0, err
	}

	switch op {
	case "+":
		return Add(a, b), nil
	case "-":
		return Sub(a, b), nil
	case "*", "x":
		return Mul(a, b), nil
	case "/":
		return Divide(a, b)
	default:
		return 0, &InputError{Value: op, Reason: "operator must be one of + - * x /"}
	}
}

func parseNumber(s string) (float64, error) {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, &InputError{Value: s, Reason: "not a number"}
	}
	return n, nil
}
