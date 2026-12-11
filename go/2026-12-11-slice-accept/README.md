# 2026-12-11 ｜ 独立验收：Slice 共享与三索引切片

阶段一 · Go 基础深化 · 不参考 `go/2026-12-11-slice-map/`，独立完成。

通过后 `docs/progress.md` 里 Slice 部分才能标「已掌握」。

## 这道题在复现什么

一个真实 bug：分页函数 `pageOf` 返回 `all[from:to]`，调用方拿到后 `append` 一条，结果**原数组被改了**，另一个请求读到脏数据。

题目要求你把「有 bug 的版本」和「修好的版本」都写出来，跑一遍看差别。

## 运行方式（PowerShell）

```powershell
cd D:\mycode\studyInMyLife\go
go run .\2026-12-11-slice-accept\main.go
```

初始状态两个函数都返回 `nil`，输出是空值。

## 两个空

| 空 | 函数 | 要求 |
|---|---|---|
| 1 | `firstN` | 返回前 n 个元素；`cap(结果) == n`；越界返回 error；**只用一个切片表达式**，禁止 `make` / `copy` / `slices.Clone` |
| 2 | `unsafeFirstN` | 直接返回 `all[:n]`，不加任何限制，用来复现污染 |

限制「只用一个切片表达式」是故意的：这题考的就是**三索引切片** `all[low:high:max]`。

## 预期输出（全部写对后）

```text
safe: [a b] cap=2 err=<nil>
unsafe: [a b] cap=4
append safe 之后 all = [a b c d]
append unsafe 之后 all = [a b X d]
firstN(all, 9) err = n 超出范围: 9 > 4
```

第三、四行是这次验收的重点：同一句 `append(..., "X")`，作用在 `cap=2` 的切片上不会动 `all`，作用在 `cap=4` 的切片上会把 `all[2]` 覆盖掉。

## 判定标准（5 条）

1. `safe` 的 `cap` 是 2，`unsafe` 的 `cap` 是 4。
2. `append safe 之后 all = [a b c d]`（没被污染）。
3. `append unsafe 之后 all = [a b X d]`（被污染，`all[2]` 从 `c` 变成 `X`）。
4. `firstN(all, 9)` 返回错误 `n 超出范围: 9 > 4`，且第一个返回值是 `nil`。
5. 记录区三问都写，第 2 问要说出第三个位置（max）控制的是 `cap`。

## 卡住了怎么求助

说清：第几个空、终端完整输出、你试过的写法。别只贴一句“不对”。

## 完成后

结论写进 `notes/stage1-go-linux/2026-12-11-slice.md`，`docs/progress.md` 里 Slice 标「已掌握」，Map 下一节开始。
