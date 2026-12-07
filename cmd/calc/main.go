package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/Aakash-Gupta101/go-basics/calc"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: calc <number> <+|-|x|/> <number>")
		os.Exit(2)
	}

	result, err := calc.Eval(os.Args[1], os.Args[2], os.Args[3])

	var inputErr *calc.InputError
	switch {
	case errors.Is(err, calc.ErrDivideByZero):
		fmt.Fprintln(os.Stderr, "error: you cannot divide by zero")
		os.Exit(1)
	case errors.As(err, &inputErr):
		fmt.Fprintln(os.Stderr, "error:", inputErr)
		os.Exit(2)
	case err != nil:
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println(result)
}
