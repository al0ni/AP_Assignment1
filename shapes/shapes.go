package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

func ShowShapes() {
	figures := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	names := []string{"Rectangle", "Circle", "Square", "Triangle"}
	for i, shape := range figures {
		area := shape.Area()
		perimeter := shape.Perimeter()
		fmt.Printf("%s area: %.2f perimeter: %.2f\n", names[i], area, perimeter)
	}
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (rectangle Rectangle) Area() float64 {
	return rectangle.Width * rectangle.Height
}

func (rectangle Rectangle) Perimeter() float64 {
	return 2 * (rectangle.Width + rectangle.Height)
}

type Circle struct {
	Radius float64
}

func (circle Circle) Area() float64 {
	return math.Pi * circle.Radius * circle.Radius
}

func (circle Circle) Perimeter() float64 {
	return 2 * math.Pi * circle.Radius
}

type Square struct {
	Side float64
}

func (square Square) Area() float64 {
	return square.Side * square.Side
}

func (square Square) Perimeter() float64 {
	return 4 * square.Side
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (triangle Triangle) Area() float64 {
	halfPerimeter := triangle.Perimeter() / 2

	a := halfPerimeter - triangle.SideA
	b := halfPerimeter - triangle.SideB
	c := halfPerimeter - triangle.SideC
	return math.Sqrt(halfPerimeter * a * b * c)
}

func (triangle Triangle) Perimeter() float64 {
	return triangle.SideA + triangle.SideB + triangle.SideC
}
