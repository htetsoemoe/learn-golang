package main
import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Rectangle struct {
	Width float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return  math.Pi * c.Radius * c.Radius
}

// Polymorphism with Interface in Go
func printArea(s Shape) {
	fmt.Printf("The area of the shape is %f\n", s.Area())
}

func main() {
	rect := Rectangle{
		Width: 10,
		Height: 5,
	}
	circ := Circle{
		Radius: 5,
	}

	printArea(rect)
	printArea(circ)
}