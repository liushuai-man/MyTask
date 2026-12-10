package main

import "fmt"

// type User struct {
// 	Name  string
// 	Email string
// }

// func updateEmail(u *User, email string) {
// 	u.Email = email
// }

// type Point struct {
// 	X int
// 	Y int
// }

// type Address struct {
// 	City string
// }

// type Admin struct {
// 	User
// 	Address
// 	Level int
// }

// func (u User) DisplayName() string {
// 	return u.Name + " <" + u.Email + ">"
// }

// func (u *User) Rename(name string) {
// 	u.Name = name
// }

type Wallet struct {
	Owner   string
	Balance float64
}

func (w Wallet) GetBalance() float64 {
	return w.Balance
}

func (w *Wallet) Deposit(amount float64) {
	w.Balance += amount
}

func (w *Wallet) Withdraw(amount float64) bool {
	if amount > w.Balance {
		return false
	}
	w.Balance -= amount
	return true
}
func (w Wallet) Summary() string {
	return fmt.Sprintf("Owner: %s, Balance: %.2f", w.Owner, w.Balance)
}

type Savings struct {
	Wallet
	Rate float64
}
