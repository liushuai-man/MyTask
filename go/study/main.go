package main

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

	// q := Wallet{
	// 	Owner:   "Alice",
	// 	Balance: 0,
	// }
	// s := Savings{
	// 	Wallet: Wallet{},
	// 	Rate:   0.05,
	// }
	// fmt.Println(s.Owner)
	// q.Deposit(100)
	// fmt.Println(q.Balance)      // Output: 100
	// fmt.Println(q.Withdraw(30)) // Output: true
	// fmt.Println(q.Withdraw(100))
	// fmt.Println(q.Balance) // Output: 70
	// s.Deposit(50)
	// fmt.Println(s.Balance) // Output: 50
	// fmt.Println(s.Summary())
	// fmt.Printf("%p \n %p \n", &s.Balance, &s.Wallet.Balance)

	// 用你已有的 Wallet 和 Account 接口
	// var a Account                       // 没赋值
	// fmt.Println("a == nil ?", a == nil) // 预期 true

	// var w *Wallet                       // nil 指针
	// var b Account = w                   // 装进去
	// fmt.Println("b == nil ?", b == nil) // 预期 false ← 关键
	// fmt.Println("b 打印出来:", b)           // 预期 <nil> ← 迷惑点

	// // 想看穿它，用 %T（打印动态类型）
	// fmt.Printf("b 的类型是 %T，值是 %v\n", b, b)           // 预期 *main.Wallet, <nil>
	// fmt.Println("b.GetBalance() =", b.GetBalance()) // 预期 panic，因为 b 是 nil 指针

	// var x Summaryer = q // q 是 Wallet（值），Summary 是值接收者
	// fmt.Println("x ->", x.Summary())

	acceptShape()
}
