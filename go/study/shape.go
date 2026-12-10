package main

import (
	"fmt"
	"math"
)

// ---------- 接口 ----------
type Shape interface {
	Area() float64
	Name() string
}

// ---------- 两个实现 ----------
type Rect struct {
	W, H float64
}

type Circle struct {
	R float64
}

// TODO 1：补上 Rect 的两个方法，都用【值接收者】
// 值接收者的长相：func (r Rect) Area() float64   ← 括号里没有 *
// Area 返回 r.W * r.H
// Name 返回 "Rect"
func (r Rect) Area() float64 {
	return r.W * r.H
}

// TODO 1 续：Name 方法自己写，签名照着上面
func (r Rect) Name() string {
	return "Rect"
}

// TODO 2：补上 Circle 的两个方法
// Area 用【指针接收者】：func (c *Circle) Area() float64   ← 括号里有 *
// Area 返回 math.Pi * c.R * c.R
// Name 用【值接收者】，返回 "Circle"

func (c *Circle) Area() float64 {
	return math.Pi * c.R * c.R
}

func (c Circle) Name() string {
	return "Circle"
}

// ---------- 演示 ----------
func acceptShape() {
	// 步骤 A：这一版应该能编译通过
	shapes := []Shape{
		Rect{W: 2, H: 3},
		&Circle{R: 1},
	}
	for _, s := range shapes {
		fmt.Printf("%s 的面积 = %.2f\n", s.Name(), s.Area())
	}

	// 步骤 B：把上面那个 &Circle{R: 1} 改成 Circle{R: 1}（去掉 &），
	//         再 go run 一次，把报错原文抄到这里：
	// 报错原文：
	// Build Error: go build -o D:\mycode\studyInMyLife\go\study\__debug_bin.exe -gcflags all=-N -l .
	// # study/study
	// .\shape.go:55:3: cannot use Circle{…} (value of struct type Circle) as Shape value in array or slice literal: Circle does not implement Shape (method Area has pointer receiver) (exit status 1)
	// 我的理解：
	// 1) Rect 不用 & 就能放进去，是因为它的 Area 和 Name 都是 ___值___ 接收者，
	//    所以 ___Rect___ 的方法集里本来就有这两个方法。
	// 2) Circle 必须加 &，是因为它的 Area 用的是 __指针____ 接收者，这个方法只出现在
	//    ___*Circle___ 的方法集里；加 & 就是把类型从 ____值__ 换成了 ____指针__。
	// 步骤 C：改回去（加回 &），确认又能跑
}
