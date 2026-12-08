package main

import (
	"fmt"

	"github.com/Aakash-Gupta101/go-basics/shapes"
)

func main() {
	door := &shapes.Rectangle{Width: 1, Height: 2}
	wheel := &shapes.Circle{Radius: 0.5}

	list := []shapes.Shape{
		shapes.Named{Shape: door, Name: "door"},
		shapes.Named{Shape: wheel, Name: "wheel"},
	}

	for _, s := range list {
		fmt.Println(s)
	}
	fmt.Println("largest:", shapes.Largest(list...))

	wheel.Scale(3)
	fmt.Println("after wheel.Scale(3):")
	for _, s := range list {
		fmt.Println(s)
	}
	fmt.Println("largest:", shapes.Largest(list...))
}
