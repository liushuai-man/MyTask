# 2026-12-10 ｜ Defer、Panic、Recover

阶段一 · Go 基础深化 · Defer、Panic、Recover（interface 章节的遗留问题在这里补上）

## 这个练习要证明什么

1. `defer` 后进先出（LIFO），在函数返回前才执行。
2. `defer` 的参数在写那一行时就求值，闭包里读的是执行时的值。
3. 命名返回值可以被 `defer` 修改 —— 这是「panic 转 error」的标准写法。
4. `recover` 只在 `defer` 里生效，拦住 panic 让程序继续跑。

## 文件怎么用

`main.go` 分两块，**你只在第二块里写**：

| 区块 | 内容 | 你要做的事 |
|---|---|---|
| 基础代码（不用修改） | `stageA/B/C`、`main` | 一行都不改 |
| 作答区（只在这里写） | `runOrderDemo`、`runValueDemo`、`divide`、`safeCall` + 记录区 | 把 ✍️ 标记处补上 |

## 运行方式（PowerShell）

```powershell
cd D:\mycode\studyInMyLife\go
go run .\2026-12-10-defer-panic-recover\main.go
```

第一次运行**会崩**，这是正常的：步骤 4 的 panic 还没人拦。崩意味着语法没问题，逻辑没写完。

## 步骤

| 步骤 | 在哪写 | 写什么 | 提示 |
|---|---|---|---|
| 1 | `runOrderDemo` | 三行 `defer fmt.Println(...)` | 先注册的后执行，所以要打印 3 → 2 → 1 |
| 2 | `runValueDemo` | 2.1 参数版、2.2 闭包版 | 参数版是 1，闭包版是 2 |
| 3 | `divide` | `defer` + `recover` 改 `err`；`b == 0` 时 panic；否则算 `result` | 命名返回值才能被 defer 改 |
| 4 | `safeCall` | `defer` 里 `recover()` 并打印 | recover 必须直接写在 defer 的匿名函数里 |
| 记录区 | 文件末尾 | 猜的顺序、结论、报错原文、理解 | 写文字，不算代码 |

## 预期输出（全部写对后）

```text
—— 步骤 1：defer 的执行顺序 ——
① 函数体开始
② 函数体结束（下面三行才是 defer 打的）
defer 3
defer 2
defer 1
—— 步骤 2：defer 的参数什么时候求值 ——
主函数里最后看到的 x = 2
闭包版 x = 2
参数版 x = 1
—— 步骤 3：defer 改命名返回值（panic → error）——
10 / 2 = 5 , err = <nil>
1 / 0 = 0 , err = 除数不能为 0
—— 步骤 4：panic 只炸自己，不炸进程 ——
safeCall 里，panic 之前
recover 到： 下游服务不可用（这行不要动）
safeCall 正常返回
main 走到最后一行
```

（步骤 2 的「闭包版」和「参数版」顺序由你写的先后决定，只要闭包版是 2、参数版是 1 就对。）

## 验收标准（四条）

1. 步骤 1 输出严格是 `defer 3` → `defer 2` → `defer 1`。
2. 步骤 2 参数版打印 `1`、闭包版打印 `2`，并且能在记录区解释为什么。
3. 步骤 3 的 `1 / 0` 返回 `err = 除数不能为 0`，程序**没有崩**。
4. 步骤 4 打印出 `recover 到： 下游服务不可用`，并且 `main 走到最后一行` 正常打印。

## 卡住了怎么求助

贴三样回对话：`main.go` 全文、终端完整输出、卡在第几步。

## 完成后

AI 把结论写进 `notes/stage1-go-linux/2026-12-10-defer-panic-recover.md`，并更新 `docs/progress.md`。本目录代码保留。
