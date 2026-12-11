// =====================================================================
// 2026-12-11 ｜ 阶段一 ｜ Go 基础深化 ｜ 独立验收：Slice 共享与三索引切片
//
// 目标：把一个真实的线上 bug 复现出来，再修掉它。
//   场景：分页函数返回 all[:n]，调用方 append 一条，把原数组后面的数据覆盖了。
//   你要写两个函数：一个是"会污染原数组"的版本，一个是"不污染"的版本，
//   然后观察同一段 append 代码在两者身上产生什么不同结果。
//
// 运行：
//   cd D:\mycode\studyInMyLife\go
//   go run .\2026-12-11-slice-accept\main.go
//
// 现在跑不会崩，两个函数都返回 nil，输出是空值。
// =====================================================================

package main

import "fmt"

// =====================================================================
// 基础代码（不用修改）
// =====================================================================

func main() {
	all := []string{"a", "b", "c", "d"}

	safe, err := firstN(all, 2)
	fmt.Printf("safe: %v cap=%d err=%v\n", safe, cap(safe), err)

	unsafe := unsafeFirstN(all, 2)
	fmt.Printf("unsafe: %v cap=%d\n", unsafe, cap(unsafe))

	// 同一句 append，作用在 safe 上不应该动 all
	safe = append(safe, "X")
	fmt.Printf("append safe 之后 all = %v\n", all)

	// 作用在 unsafe 上则会把 all 踩坏
	unsafe = append(unsafe, "X")
	fmt.Printf("append unsafe 之后 all = %v\n", all)

	_, err = firstN(all, 9)
	fmt.Println("firstN(all, 9) err =", err)
}

// =====================================================================
// 作答区（只在这里写，上面和下面的代码都不用动）
// =====================================================================

// 验收 1：firstN 返回 all 的前 n 个元素，且**结果不能和 all 共享可写的容量**。
//
//	要求：
//	  - n < 0 或 n > len(all)：返回 nil 和 error，错误文案是 n 超出范围: 9 > 4 这种格式
//	    （提示：fmt.Errorf("n 超出范围: %d > %d", n, len(all))）
//	  - 正常情况：返回前 n 个元素，且 cap(结果) == n
//	  - **只许用一个切片表达式**，不许 make、不许 copy、不许 slices.Clone
//	  - 预期：safe: [a b] cap=2 err=<nil>
func firstN(all []string, n int) ([]string, error) {
	// ✍️ 在这里写

	return nil, nil
}

// 验收 2：unsafeFirstN 故意返回 all[:n]，不加任何限制，用来复现污染。
//
//	要求：
//	  - 一行就能写完，直接返回 all[:n]，不做校验
//	  - 预期：unsafe: [a b] cap=4    ← cap 是 4 而不是 2，这就是祸根
func unsafeFirstN(all []string, n int) []string {
	// ✍️ 在这里写

	return nil
}

// =====================================================================
// 记录区（不算代码，写文字；不写会扣验收分）
// =====================================================================

// ✍️ 1. append safe 之后 all 没变、append unsafe 之后 all 变成 [a b X d]，区别只在两个字：cap。
//       用 cap 解释这两行结果为什么不同（两句话）。

// ✍️ 2. 你在 firstN 里用的切片表达式是 all[?:?:?]，三个位置分别叫什么？
//       中间那个才是决定 len 的，最后那个决定的是什么？（一句话）

// ✍️ 3. 线上遇到 pageOf 这种"返回子切片给调用方 append"的代码，你以后会怎么改？（一句话）

// ✍️ 4. 报错原文（哪一步崩了就把终端最后几行抄在这里；没崩就写「无」）：
