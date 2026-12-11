# 2026-12-11 ｜ Slice 的底层机制

阶段一 · Go 基础深化 · 本节只做 Slice；Map（哈希冲突、扩容、非并发安全）放下一节。

## 运行方式（PowerShell）

```powershell
cd D:\mycode\studyInMyLife\go
go run .\2026-12-11-slice-map\main.go
```

初始状态能编译、能运行，但每个实验都只有标题，没有数据——占了哪些空一目了然。

## 五个实验各考什么

| 实验 | 函数 | 观察点 | 一句话结论 |
|---|---|---|---|
| 1 | `growDemo` | len / cap 的变化 | cap 不够才扩容，小切片一般翻倍 |
| 2 | `aliasDemo` | 改子切片，原切片跟着变 | 切片是底层数组的视图 |
| 3 | `appendAliasDemo` | append 写进共享数组，外层 len 不变 | “看不见”不等于“没发生” |
| 4 | `passDemo` | 改元素有效、append 无效 | 传参拷贝的是切片头，不是数组 |
| 5 | `nilVsEmptyDemo` | `var a []int` vs `[]int{}` | JSON 里一个 `null` 一个 `[]` |

## 预期输出（全部写对后）

```text
—— 实验 1：append 的扩容节奏 ——
第 1 次 append 后: len=1 cap=1 [1]
第 2 次 append 后: len=2 cap=2 [1 2]
第 3 次 append 后: len=3 cap=4 [1 2 3]
第 4 次 append 后: len=4 cap=4 [1 2 3 4]
第 5 次 append 后: len=5 cap=8 [1 2 3 4 5]
—— 实验 2：切片共享底层数组 ——
s: len=3 cap=3 [1 99 3]
sub: len=2 cap=2 [99 3]
—— 实验 3：append 写进共享数组，外层 len 不变 ——
—— append 之前 ——
s: len=3 cap=4 [1 2 3]
sub: len=2 cap=3 [2 3]
—— append 之后 ——
s: len=3 cap=4 [1 2 3]
sub: len=3 cap=3 [2 3 7]
s[:4]: len=4 cap=4 [1 2 3 7]
—— 实验 4：传进函数，改元素有效，append 无效 ——
modifyFirst 之后: [9 2]
appendInside 之后: [9 2]
—— 实验 5：nil 切片 vs 空切片 ——
a: nil=true len=0 json=null
b: nil=false len=0 json=[]
c: nil=false len=0 json=[]
```

本机是 Go 1.27.1，小切片扩容是翻倍，所以 cap 序列是 1 / 2 / 4 / 4 / 8。换 Go 版本或元素类型变化时，序列可能不同，只要 `cap >= len` 且每次扩容后 cap 变大就算对。

## 判定标准（4 条）

1. 实验 1 的 cap 序列与上面一致（1、2、4、4、8）。
2. 实验 2 里 `s` 打印出 `[1 99 3]`——说明两个切片共享数组。
3. 实验 3 里 `s[:4]` 打印出 `[1 2 3 7]`，同时 `s` 本身仍是 `[1 2 3]`。
4. 实验 4 里 `modifyFirst 之后: [9 2]`，`appendInside 之后: [9 2]`。
5. 记录区四问全部作答，第 3 问要同时写出“切片头是拷贝”和“扩容换了数组”两点。

## 卡住了怎么求助

说清：卡在第几个实验、终端完整输出、你已经试过的写法。截图或文字都行，别只贴一句“跑不出来”。

## 完成后

结论写进 `notes/stage1-go-linux/2026-12-11-slice.md`，`docs/progress.md` 更新到「Slice 已掌握 / Map 下一节」，代码保留在本目录。
