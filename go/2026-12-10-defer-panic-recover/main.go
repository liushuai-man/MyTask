// =====================================================================
// 2026-12-10 ｜ 阶段一 ｜ Go 基础深化 ｜ Defer、Panic、Recover
//
// 目标：亲手验证四件事
//   1. defer 是「后进先出」（LIFO），并且只在函数返回前执行；
//   2. defer 的参数在「写 defer 那一行」就算好了，闭包里的变量要等真正执行时才读；
//   3. 命名返回值能被 defer 改掉 —— 这就是 panic 转 error 的标准写法；
//   4. recover 只在 defer 里生效，能拦住 panic 让程序继续往下跑。
//
// 怎么用这个文件：
//   1. 上面的「基础代码（不用修改）」区：结构体、演示函数、main 都写好了，一个字都不动。
//   2. 下面的「作答区（只在这里写）」区：所有要写的东西都集中在那一块，每处有 ✍️ 标记。
//   3. 改完就跑：
//
//      cd D:\mycode\studyInMyLife\go
//      go run .\2026-12-10-defer-panic-recover\main.go
//
// 提示：一开始直接运行会崩（步骤 4 的 panic 没人拦），这是故意的，不是语法错误。
// =====================================================================

package main

import "fmt"

// =====================================================================
// 基础代码（不用修改）
// =====================================================================

// 步骤 1、2：defer 的执行顺序与参数求值时机。
func stageA() {
	fmt.Println("—— 步骤 1：defer 的执行顺序 ——")
	runOrderDemo()

	fmt.Println("—— 步骤 2：defer 的参数什么时候求值 ——")
	runValueDemo()
}

// 步骤 3：把 panic 转成 error 返回。
//
// 预期输出（写完作答区之后）：
//
//	10 / 2 = 5 , err = <nil>
//	1 / 0 = 0 , err = 除数不能为 0
func stageB() {
	fmt.Println("—— 步骤 3：defer 改命名返回值（panic → error）——")

	v, err := divide(10, 2)
	fmt.Printf("10 / 2 = %d , err = %v\n", v, err)

	v, err = divide(1, 0)
	fmt.Printf("1 / 0 = %d , err = %v\n", v, err)
}

// 步骤 4：让 panic 只炸掉 safeCall 自己，main 继续跑完。
//
// 预期输出（写完作答区之后）：
//
//	—— 步骤 4：panic 只炸自己，不炸进程 ——
//	safeCall 里，panic 之前
//	recover 到： 下游服务不可用（这行不要动）
//	safeCall 正常返回
//	main 走到最后一行
func stageC() {
	fmt.Println("—— 步骤 4：panic 只炸自己，不炸进程 ——")
	safeCall()
	fmt.Println("safeCall 正常返回")
	fmt.Println("main 走到最后一行")
}

func main() {
	stageA()
	stageB()
	stageC()
}

// =====================================================================
// 作答区（只在这里写，上面和下面的代码都不用动）
// =====================================================================
//
// 先猜再看：步骤 1 里三条 defer 谁先打印？把答案写在记录区，再运行对答案。

// 步骤 1：用 defer 在函数返回前打印三行，让控制台顺序变成 3 → 2 → 1。
//
//	规则：defer 是「后进先出」，最后注册的最先执行。
//	要求：只加三行 defer，别动已有的两行打印。
func runOrderDemo() {
	fmt.Println("① 函数体开始")

	defer fmt.Println("defer 1")
	defer fmt.Println("defer 2")
	defer fmt.Println("defer 3")
	// ✍️ 在这里写三行 defer，分别打印 "defer 1"、"defer 2"、"defer 3"
	//    提示：defer fmt.Println("defer 1")

	fmt.Println("② 函数体结束（下面三行才是 defer 打的）")
}

// 步骤 2：同一个变量 x，defer 的「参数版」和「闭包版」打印出来的值不一样。
//
//	要求：
//	  2.1 写一条 defer，用参数形式打印 x，要打印出 1
//	  2.2 写一条 defer，用匿名函数（闭包）打印 x，要打印出 2
func runValueDemo() {
	x := 1
	defer fmt.Println("参数版 x =", x)
	// ✍️ 2.1 参数版：把 x 当参数直接传给 Println
	//    提示：defer fmt.Println("参数版 x =", x)

	x = 2
	defer func() {
		fmt.Println("闭包版 x =", x)
	}()
	// ✍️ 2.2 闭包版：defer func() { ... }()
	//    提示：里面再调用 fmt.Println("闭包版 x =", x)

	fmt.Println("主函数里最后看到的 x =", x)
}

// 步骤 3：把「除数为 0」这种失败，用 error 返回，而不是让进程崩掉。
//
//	关键：result、err 写在返回值列表里，叫「命名返回值」，
//	     所以 defer 里的匿名函数可以直接给它们赋值。
func divide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("除数不能为 0")
		}
	}()
	// ✍️ 3.1 先写一条 defer：用匿名函数 recover() 拿到非 nil 时，把 err 赋成
	//        fmt.Errorf("除数不能为 0")
	//        提示：
	//          defer func() {
	//              if r := recover(); r != nil { ... }
	//          }()
	if b == 0 {
		panic("除数不能为 0")
	}
	// ✍️ 3.2 如果 b == 0，就 panic("除数不能为 0")
	result = a / b
	// ✍️ 3.3 没有异常时，把结果算出来赋给 result

	return // 这一行别动：命名返回值会自动带出去
}

// 步骤 4：panic 已经写在下面了（别删），你负责把它拦住。
func safeCall() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recover 到：", r)
		}
	}()
	// ✍️ 4.1 写一条 defer，用 recover() 拦住 panic，打印 "recover 到：" + panic 的内容
	//        提示：
	//          defer func() {
	//              if r := recover(); r != nil {
	//                  fmt.Println("recover 到：", r)
	//              }
	//          }()

	fmt.Println("safeCall 里，panic 之前")

	panic("下游服务不可用（这行不要动）")
}

// =====================================================================
// 记录区（不算代码，写文字）
// =====================================================================

// ✍️ 步骤 1 之前先猜：三条 defer 的打印顺序是
// 我猜：321

// ✍️ 步骤 2 的结论：为什么「参数版」是 1，而「闭包版」是 2？（两句话）
// 1) 参数版在 defer 语句执行时就确定了变量的值
// 2) 闭包版在匿名函数执行时才确定变量的值

// ✍️ 报错原文（如果哪一步崩了，把终端里最后几行抄在这里）：

// ✍️ 我的理解（一句话：为什么 recover 必须写在 defer 里？）：
