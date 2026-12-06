package main

import (
	"fmt"
	"math"
)

// Shape Interface
type Shape interface{
	Area() float64
} 

// Rectangle struct
type Rectangle struct {
	Width float64
	Height float64
}

// Go has no implements keyword, but Go compiler automatically know about interface implement or satisfy
// Rectangle implements (satisfy) Shape interface
func (r Rectangle) Area() float64 {
	return  r.Width * r.Height
}

// Circle struct
type Circle struct {
	Radius float64
}

// Circle implements (satisfy) Shape interface
func (c Circle) Area() float64 {
	return  math.Pi * c.Radius * c.Radius
}

func main()  {
	rect := Rectangle{
		Width: 10,
		Height: 5,
	}
	circ := Circle{
		Radius: 7,
	}

	// Use rectangle and circle area method
	fmt.Println("Rectangle Area:", rect.Area())
	fmt.Println("Circle Area:", circ.Area())
}