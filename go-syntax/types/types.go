// 演示结构体、方法、指针接收者和接口。
package main

import (
	"fmt"
	"math"
)

// Point 是二维坐标点。
type Point struct {
	X, Y float64
}

// Move 返回值接收者修改后的副本，原值不变。
func (p Point) Move(dx, dy float64) Point {
	p.X += dx
	p.Y += dy
	return p
}

// Scale 使用指针接收者原地缩放。
func (p *Point) Scale(f float64) {
	p.X *= f
	p.Y *= f
}

// String 让 Point 实现 fmt.Stringer。
func (p Point) String() string {
	return fmt.Sprintf("(%g, %g)", p.X, p.Y)
}

// Shape 是所有可计算面积的图形。
type Shape interface {
	Area() float64
}

// Circle 是圆形。
type Circle struct {
	Radius float64
}

// Area 返回圆面积。
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Rect 是矩形。
type Rect struct {
	Width, Height float64
}

// Area 返回矩形面积。
func (r Rect) Area() float64 {
	return r.Width * r.Height
}

// TotalArea 返回所有图形的面积之和。
func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func main() {
	p := Point{X: 1, Y: 2}
	next := p.Move(1, 1)
	p.Scale(2)
	fmt.Println(p, next)

	shapes := []Shape{
		Circle{Radius: 1},
		Rect{Width: 2, Height: 3},
	}
	fmt.Printf("%.2f\n", TotalArea(shapes))
}
