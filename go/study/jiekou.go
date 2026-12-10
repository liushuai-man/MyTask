package main

// import "fmt"

type Account interface {
	Deposit(amount float64)
	Withdraw(amount float64) bool
	GetBalance() float64 // ← 用方法"暴露"字段，而不是写字段
}

type Summaryer interface {
	Summary() string
}
