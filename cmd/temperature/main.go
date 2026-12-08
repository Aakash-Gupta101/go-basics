package main

import (
	"fmt"
	"os"
	"strconv"
)

func celsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: temperature <celsius>")
		os.Exit(1)
	}

	c, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Printf("%q is not a number, please enter a temperature like 37\n", os.Args[1])
		os.Exit(1)
	}

	fmt.Printf("%.2f\n", celsiusToFahrenheit(c))
}
