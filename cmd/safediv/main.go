package main

import (
	"errors"
	"fmt"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

func sum(nums ...float64) float64 {
	total := 0.0
	for _, n := range nums {
		total += n
	}
	return total
}

func stats(nums ...float64) (lowest, highest, average float64) {
	if len(nums) == 0 {
		return
	}
	lowest, highest = nums[0], nums[0]
	for _, n := range nums {
		if n < lowest {
			lowest = n
		}
		if n > highest {
			highest = n
		}
	}
	average = sum(nums...) / float64(len(nums))
	return
}

func main() {
	defer fmt.Println("done")

	result, err := divide(10, 4)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("10 / 4 =", result)
	}

	_, err = divide(1, 0)
	if err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("sum(1, 2, 3, 4) =", sum(1, 2, 3, 4))

	lowest, highest, average := stats(4, 8, 15, 16, 23, 42)
	fmt.Printf("stats: lowest=%.2f highest=%.2f average=%.2f\n", lowest, highest, average)
}
