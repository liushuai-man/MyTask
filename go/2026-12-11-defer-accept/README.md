# 2026-12-11 ｜ 独立验收：Defer、Panic、Recover

阶段一 · Go 基础深化 · 本次不看 `go/2026-12-10-defer-panic-recover/`，独立完成。

验收通过后，`docs/progress.md` 里这一项才能从「待独立验收」改成「已掌握」。

## 运行方式（PowerShell）

```powershell
cd D:\mycode\studyInMyLife\go
go run .\2026-12-11-defer-accept\main.go
```

初始状态能编译、能运行，但输出是占位值（验收 1 什么都不打印，验收 4 全是 `<nil>`）。

## 四个空，各考什么

| 空 | 函数 | 考的是 | 关键词 |
|---|---|---|---|
| 1 | `handleResources` | defer 后进先出 | 先登记的最后执行 |
| 2 | `handle` | panic 转 error | defer + recover + 命名返回值 |
| 3 | `measure` | 闭包读的是执行时的值 | start 必须在登记时记录 |
| 4 | `right` | recover 必须直接写在被 defer 的函数里 | 中间不能隔一层函数 |

caseA / caseB / recoverToErr / try 是基础代码，**不要改**，它们是验收 4 的对照实验。

## 预期输出（全部写对后）

```text
—— 验收 1：资源逆序关闭 ——
open A
open B
open C
close C
close B
close A
—— 验收 2：panic 转 error ——
handle("ok") -> err = <nil>
handle("bad") -> err = 处理 "bad" 失败: 下游超时
—— 验收 3：defer 计时 ——
[查数据库] 耗时 30.1ms
—— 验收 4：recover 的位置 ——
caseA -> recoverToErr 接住: 下游服务挂了
caseB -> 外层兜住: 下游服务挂了
right -> right 接住: 下游服务挂了
```

验收 3 的耗时数字每次不同，只要 `>= 30ms` 就算对。

## 判定标准（5 条，全中才算通过）

1. 验收 1 的关闭顺序严格是 `close C` → `close B` → `close A`，且代码里只有 `defer`，没有手写的 `fmt.Println("close ...")` 正常调用。
2. 验收 2 里 `handle("bad")` 返回 `处理 "bad" 失败: 下游超时`，进程没有崩。
3. 验收 3 打印出 `[查数据库] 耗时`，数值 >= 30ms。
4. 验收 4 的 `right` 打印 `right 接住: 下游服务挂了`，不是 `外层兜住`。
5. 记录区 4 个问题都写了，第 3 题能指出「caseB 的 recover 被包在匿名函数里，不是直接被 defer 调用的那一层」。

## 卡住了怎么求助

不要把四个空一起贴。按这个格式说清楚：

1. 卡在第几个空、哪个函数；
2. 终端的完整输出（包括 panic 栈，如果有）；
3. 你已经试过的写法。

## 完成后

AI 把结论写进 `notes/stage1-go-linux/2026-12-11-defer-panic-recover.md`，更新 `docs/progress.md`，代码保留在本目录。
