// =====================================================================
// 2026-12-11 ｜ 阶段一 ｜ Go 基础深化 ｜ 独立验收：Defer、Panic、Recover
//
// 目标：不翻上一份练习（go/2026-12-10-defer-panic-recover/），独立写完 4 个空。
//   1. 资源逆序关闭：defer 后进先出
//   2. panic 转 error：defer + recover + 命名返回值
//   3. defer 计时：闭包在「执行时」读值
//   4. 说清 recover 为什么必须「直接」写在被 defer 的函数里
//
// 运行：
//   cd D:\mycode\studyInMyLife\go
//   go run .\2026-12-11-defer-accept\main.go
//
// 现在直接跑不会崩，但输出的都是占位值。验收标准见同目录 README.md。
// =====================================================================

package main

import (
	"fmt"
	"time"
)

// =====================================================================
// 基础代码（不用修改）
// =====================================================================

func main() {
	fmt.Println("—— 验收 1：资源逆序关闭 ——")
	handleResources()

	fmt.Println("—— 验收 2：panic 转 error ——")
	for _, req := range []string{"ok", "bad"} {
		err := handle(req)
		fmt.Printf("handle(%q) -> err = %v\n", req, err)
	}

	fmt.Println("—— 验收 3：defer 计时 ——")
	stop := measure("查数据库")
	time.Sleep(30 * time.Millisecond)
	stop()

	fmt.Println("—— 验收 4：recover 的位置 ——")
	fmt.Println("caseA ->", try(caseA))
	fmt.Println("caseB ->", try(caseB))
	fmt.Println("right ->", try(right))
}

// caseA：recover 写在「直接被 defer 的函数」recoverToErr 里。
func caseA() (err error) {
	defer recoverToErr(&err)
	panic("下游服务挂了")
}

// caseB：recover 写在「被 defer 的匿名函数又调用进去的」recoverToErr 里。
func caseB() (err error) {
	defer func() { recoverToErr(&err) }()
	panic("下游服务挂了")
}

func recoverToErr(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("recoverToErr 接住: %v", r)
	}
}

// try 是外层保险：把 fn 的 panic 兜成 error。
// 验收 4 用它观察 panic 逃到了哪一层：被 fn 自己接住，还是逃到 try。
func try(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("外层兜住: %v", r)
		}
	}()
	return fn()
}

// =====================================================================
// 作答区（只在这里写，上面和下面的代码都不用动）
// =====================================================================

// 验收 1：打印 open A / open B / open C，然后让关闭顺序是 C → B → A。
//
//	要求：
//	  - 三行 open 照抄，不要改；
//	  - 关闭必须用 defer，不许手写三行 close；
//	  - 预期输出：open A / open B / open C / close C / close B / close A
func handleResources() {
	// ✍️ 在这里写：先打印 open A、open B、open C，并登记三条 defer 打印 close

}

// 验收 2：req == "bad" 时 panic("下游超时")，用 defer 把它变成 error 返回。
//
//	要求：
//	  - req == "ok"：返回 nil；
//	  - req == "bad"：panic("下游超时")，最终 err = 处理 "bad" 失败: 下游超时
//	  - 进程不许崩；
//	  - 提示：fmt.Errorf("处理 %q 失败: %v", req, r)
func handle(req string) (err error) {
	// ✍️ 在这里写

	return
}

// 验收 3：返回一个 stop 函数，调用 stop 时打印 [名字] 耗时 xxx。
//
//	要求：
//	  - 调用 stop() 打印：fmt.Printf("[%s] 耗时 %v\n", name, time.Since(start))
//	  - start 在 measure 被调用时就记录（不是 stop 时才记录）；
//	  - 判定：打印出来的耗时 >= 30ms（main 里 Sleep 了 30ms）。
func measure(name string) (stop func()) {
	// ✍️ 在这里写：记录 start，返回一个闭包

	return func() {}
}

// 验收 4：写一个 right()，自己把 panic 接住，err = right 接住: 下游服务挂了
//
//	要求：
//	  - 结构上参考 caseA、caseB，但比 caseB 更直接；
//	  - 用命名返回值 err；
//	  - panic 的内容固定是 "下游服务挂了"；
//	  - 预期：right -> right 接住: 下游服务挂了（不是「外层兜住」）
func right() (err error) {
	// ✍️ 在这里写

	return
}

// =====================================================================
// 记录区（不算代码，写文字；不写会扣验收分）
// =====================================================================

// ✍️ 1. 验收 1 里，为什么「先登记 close A」最后才关 A？（一句话）

// ✍️ 2. 验收 3 里，如果把 start := time.Now() 写在返回的闭包里（也就是 stop 被调用时才执行），
//      打印出来的耗时大概是多少？为什么？

// ✍️ 3. 验收 4 里，caseA 能接住、caseB 接不住，区别到底在哪一行？（两句话）

// ✍️ 4. 报错原文（哪一步崩了就把终端最后几行抄在这里；没崩就写「无」）：
