package shapes

import (
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}
type Circle struct {
	Radius float64
}

type Square struct {
	Side float64
}
type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (r Rectangle) Area() float64 {
	var area float64
    area=r.Height*r.Width
	return area
}

func (r Rectangle) Perimeter() float64 {
    var perim float64
	perim = (r.Height*2)+(r.Width*2)
	return perim
}

func (c Circle) Area() float64 {
    var area float64
	area = (c.Radius*c.Radius)*math.Pi
	return area
}

func (c Circle) Perimeter() float64 {
    var perim float64
	perim = c.Radius*2*math.Pi
	return perim
}

func (s Square) Area() float64 {
    var area float64
	area = s.Side*s.Side
	return area
}

func (s Square) Perimeter() float64 {
    var perim float64
	perim = s.Side*4
	return perim
}

func (t Triangle) Area() float64 {
    var area float64
	var halfperim float64
	halfperim =(t.SideA+t.SideB+t.SideC)/2
	area = math.Sqrt(halfperim*(halfperim-t.SideA)*(halfperim-t.SideB)*(halfperim-t.SideC))
	return area
}

func (t Triangle) Perimeter() float64 {
    var perim float64
	perim = t.SideA+t.SideB+t.SideC
	return perim
}

