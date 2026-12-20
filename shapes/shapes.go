package shapes

import (
	"fmt"
	"math"
	"strings"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Rectangle struct {
	Width  float64
	Height float64
}
type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}
type Circle struct {
	Radius float64
}
type Square struct {
	Sidde float64
}

func (rect Rectangle) Area() float64 {
	return rect.Width * rect.Height
}
func (rect Rectangle) Perimeter() float64 {
	return 2 * (rect.Width + rect.Height)
}
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}
func (s Square) Area() float64 {
	return s.Sidde * s.Sidde
}
func (s Square) Perimeter() float64 {
	return 4 * s.Sidde
}
func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	return math.Sqrt(p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC))
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func PrintShapes() {
	list := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Sidde: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for _, s := range list {
		name := strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes.")
		fmt.Printf("%s area: %.2f perimeter: %.2f\n", name, s.Area(), s.Perimeter())
	}
}
