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

func main() {
	// u := User{Name: "Alice", Email: "alice@example.com"}
	// fmt.Println(u)
	// updateEmail(&u, "newemail@example.com")
	// fmt.Println(u)

	// p1 := Point{X: 1, Y: 2}
	// p2 := p1
	// p2.X = 100
	// fmt.Println(p1.X) // Output: {1 2}

	// u1 := User{Name: "Alice", Email: "alice@example.com"}
	// fmt.Println(u1.DisplayName())

	// u1.Rename("Bob")
	// fmt.Println(u1.DisplayName())

	// a := Admin{
	// 	User:    User{Name: "Alice", Email: "alice@example.com"},
	// 	Address: Address{City: "Hangzhou"},
	// 	Level:   9,
	// }
	// fmt.Println(a.Name, a.City, a.Level)
	// a.Rename("Bob")
	// fmt.Println(a.DisplayName())
	// fmt.Printf("a.Name      = %p\n", &a.Name)
	// fmt.Printf("a.User.Name = %p\n", &a.User.Name)

	q := Wallet{
		Owner:   "Alice",
		Balance: 0,
	}
	s := Savings{
		Wallet: Wallet{},
		Rate:   0.05,
	}
	fmt.Println(s.Owner)
	q.Deposit(100)
	fmt.Println(q.Balance)      // Output: 100
	fmt.Println(q.Withdraw(30)) // Output: true
	fmt.Println(q.Withdraw(100))
	fmt.Println(q.Balance) // Output: 70
	s.Deposit(50)
	fmt.Println(s.Balance) // Output: 50
	fmt.Println(s.Summary())
	fmt.Printf("%p \n %p \n", &s.Balance, &s.Wallet.Balance)

}
