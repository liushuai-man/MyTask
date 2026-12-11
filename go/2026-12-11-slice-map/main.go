// =====================================================================
// 2026-12-11 ｜ 阶段一 ｜ Go 基础深化 ｜ Slice 的底层机制
//
// 目标：亲手看清四件事
//   1. append 什么时候扩容，cap 怎么长；
//   2. 两个切片可以共享同一块底层数组（改一个，另一个也变）；
//   3. append 会把数据写进共享数组，但外层切片的 len 不变，所以「看不见」；
//   4. 切片传进函数是拷贝「切片头」（指针 + len + cap），不是拷贝数组。
//
// 运行：
//   cd D:\mycode\studyInMyLife\go
//   go run .\2026-12-11-slice-map\main.go
//
// 现在直接跑不会崩，只是实验体是空的（只有标题和分隔线）。
// 验收标准见同目录 README.md。
//
// 说明：本节只做 Slice，Map（哈希、扩容、非并发安全）放到下一节。
// =====================================================================

package main

import (
	"encoding/json"
	"fmt"
)

// =====================================================================
// 基础代码（不用修改）
// =====================================================================

func main() {
	fmt.Println("—— 实验 1：append 的扩容节奏 ——")
	growDemo()

	fmt.Println("—— 实验 2：切片共享底层数组 ——")
	aliasDemo()

	fmt.Println("—— 实验 3：append 写进共享数组，外层 len 不变 ——")
	appendAliasDemo()

	fmt.Println("—— 实验 4：传进函数，改元素有效，append 无效 ——")
	passDemo()

	fmt.Println("—— 实验 5：nil 切片 vs 空切片 ——")
	nilVsEmptyDemo()
}

// report 打印第 n 次 append 之后的 len / cap / 内容。
func report(n int, s []int) {
	fmt.Printf("第 %d 次 append 后: len=%d cap=%d %v\n", n, len(s), cap(s), s)
}

// show 打印一个切片的 len / cap / 内容。
func show(label string, s []int) {
	fmt.Printf("%s: len=%d cap=%d %v\n", label, len(s), cap(s), s)
}

// jsonOf 把值序列化成 JSON 字符串，用来对比 nil 切片和空切片。
func jsonOf(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "err: " + err.Error()
	}
	return string(b)
}

// =====================================================================
// 作答区（只在这里写，上面和下面的代码都不用动）
// =====================================================================

// 实验 1：从 nil 切片开始，连续 append 1..5，每次打印 len / cap。
//
//	要求：循环 5 次，每次 append 一个 i，然后调用 report(i, s)。
//	预期（先猜再跑）：
//	  len=1 cap=1 → len=2 cap=2 → len=3 cap=4 → len=4 cap=4 → len=5 cap=8
func growDemo() {
	var s []int
	for i := 1; i <= 5; i++ {
		s = append(s, i)
		report(i, s)
		// ✍️ append 一个 i 进去，再 report(i, s)

	}
	_ = s // 占位：保证还没写的时候也能编译，写完可以删，留着也不会报错
}

// 实验 2：证明两个切片指向同一块底层数组。
//
//	要求：把 sub 的第 0 个元素改成 99，然后打印 s 和 sub。
//	预期：s 变成 [1 99 3]，sub 是 [99 3]。
func aliasDemo() {
	s := []int{1, 2, 3}
	sub := s[1:]
	sub[0] = 99
	// ✍️ 改 sub 的第 0 个元素

	show("s", s)
	show("sub", sub)
}

// 实验 3：制造一次「append 写进去了，但外面的 s 看不出来」。
//
//	要求：
//	  3.1 把 7 append 到 sub；
//	  3.2 打印 s 和 sub；
//	  3.3 再打印 s[:4]（s 的 cap 是 4，所以越界取到原来 len 之外的位置是合法的）。
//	预期：
//	  s      len=3 cap=4 [1 2 3]
//	  sub    len=3 cap=3 [2 3 7]
//	  s[:4]  len=4 cap=4 [1 2 3 7]   ← 7 真的写进去了
func appendAliasDemo() {
	s := make([]int, 3, 4)
	s[0], s[1], s[2] = 1, 2, 3
	sub := s[1:3] // len=2 cap=3，和 s 共享数组

	fmt.Println("—— append 之前 ——")
	show("s", s)
	show("sub", sub)
	fmt.Println("—— append 之后 ——")
	sub = append(sub, 7)
	show("s", s)
	show("sub", sub)
	show("s[:4]", s[:4])
	// ✍️ 3.1 ~ 3.3 在这里写
}

// 实验 4：切片传给函数，改元素会生效，append 不会。
//
//	要求：只写 modifyFirst 和 appendInside 两个函数体，passDemo 不用动。
//	预期：
//	  modifyFirst 之后: [9 2]      ← 改元素生效，共享数组
//	  appendInside 之后: [9 2]     ← append 了 100，外面看不到
func passDemo() {
	s := []int{1, 2}
	modifyFirst(s)
	fmt.Printf("modifyFirst 之后: %v\n", s)

	appendInside(s)
	fmt.Printf("appendInside 之后: %v\n", s)
}

func modifyFirst(s []int) {
	s[0] = 9 // ✍️ 把 s 的第 0 个元素改成 9

}

func appendInside(s []int) {
	s = append(s, 100)
	// ✍️ append 一个 100 进去（不用返回值接收，就是想看外面变不变）
}

// 实验 5：nil 切片和空切片在内存里、在 JSON 里都不一样。
//
//	要求：用下面三行打印 a、b、c。
//	  fmt.Printf("a: nil=%v len=%d json=%s\n", a == nil, len(a), jsonOf(a))
//	预期：
//	  a: nil=true  len=0 json=null    ← var a []int
//	  b: nil=false len=0 json=[]      ← b := []int{}
//	  c: nil=false len=0 json=[]      ← c := make([]int, 0)
func nilVsEmptyDemo() {
	var a []int
	b := []int{}
	c := make([]int, 0)
	fmt.Printf("a: nil=%v len=%d json=%s\n", a == nil, len(a), jsonOf(a))
	fmt.Printf("b: nil=%v len=%d json=%s\n", b == nil, len(b), jsonOf(b))
	fmt.Printf("c: nil=%v len=%d json=%s\n", c == nil, len(c), jsonOf(c))
	// ✍️ 打三行
	_, _, _ = a, b, c // 占位：保证还没写的时候也能编译，写完可以删
}

// =====================================================================
// 记录区（不算代码，写文字；不写会扣验收分）
// =====================================================================

// ✍️ 1. 实验 1 里，cap 是在哪一步变大的？用一句话说清「什么时候扩容」。
// append 时如果 len + 1 超过了 cap，就会扩容；只要还没顶到 cap，就一直原地写、cap 不变
// ✍️ 2. 实验 3 里，sub 明明没有扩容，为什么 7 能写进 s 的数组第 4 个位置？
// 因为 sub 和 s 共享同一块底层数组，虽然 sub 的长度没有扩容，但它的容量允许写入到原数组的第 4 个位置，所以 append 写入了 7。
// ✍️ 3. 实验 4 里，appendInside 里 append 了 100，为什么外面的 s 还是 [9 2]？
//       （提示：从「切片是拷贝进来的值」和「扩容会换数组」两个角度各写一句）
// 切片是拷贝进来的值，所以 appendInside 中的 s 是原切片的副本，修改不会影响外部的 s。
// 当 append 导致切片扩容时，它会分配一个新的底层数组，因此外部的 s 仍然指向原来的数组，无法看到 append 的结果。
// ✍️ 4. 实验 5 里，如果接口返回 nil 切片，前端拿到的 JSON 是什么？这算不算 bug？
// 前端拿到的 JSON 是 null，这不算 bug，因为 nil 切片在 JSON 中被表示为 null，而空切片被表示为 []。
// ✍️ 5. 报错原文（哪一步崩了就把终端最后几行抄在这里；没崩就写「无」）：
// 无
