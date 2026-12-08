# MyTask · 个人技术学习记录

> AI 助手：开始教学或整理笔记前，请先阅读 [AGENTS.md](AGENTS.md)。

后端 / 操作系统 / 计算机网络 / 服务器工程的长期学习仓库，全部内容以 Markdown 保存，持续更新。

## 目录结构

```text
.
├── AGENTS.md               # AI 教学与记录协议（AI 入口）
├── README.md               # 仓库说明与入口
├── docs/
│   ├── learning-plan.md    # 学习计划：背景、路线、验收机制（基准文档）
│   └── progress.md         # 阶段进度（唯一状态源）
├── notes/
│   ├── README.md           # 笔记归档说明
│   ├── templates/          # 每日 / 每周模板
│   └── stage1-go-linux/    # 各阶段学习笔记（stage2 ~ stage5 已预建）
└── go/ 等                  # 动手 demo，保持原位
```

## 学习目标

从 AI 全栈开发出发，逐步具备：

- 独立设计和开发 Go 后端服务
- Linux 系统操作与故障排查
- 计算机网络与协议（TCP/IP、HTTP、TLS、SSE、WebSocket、gRPC）
- 数据库与中间件（索引、事务、MVCC、Redis、消息队列）
- 服务器部署与运维（Docker、Nginx、CI/CD、Prometheus + Grafana）

详细背景、四个月路线与验收标准见 [docs/learning-plan.md](docs/learning-plan.md)。

## 用 AI 教学

把本仓库的 GitHub 链接发给 AI，或直接在 Codex 中打开本仓库。AI 会先读 [AGENTS.md](AGENTS.md)，再结合 [docs/learning-plan.md](docs/learning-plan.md) 和 [docs/progress.md](docs/progress.md) 了解目标与当前进度。

- 默认：轻量讲解，一次一个知识点，讲完用开放问题检查理解。
- 说“系统学 / 深入 / 从头学”时：按六步学习法推进，并更新进度。
- 学习过程写入 `notes/`，状态更新到 [docs/progress.md](docs/progress.md)。

## 学习方式

每个知识点严格按六步推进，不以“看完教程”为完成标准：

1. 问题引入 → 2. 原理学习 → 3. 实际操作 → 4. 故障模拟 → 5. 独立验收 → 6. 学习复盘

时间预算：每天 2 小时（理论 45 分钟 + 实践 45 分钟 + 复盘 30 分钟），每周约 14 小时。

## 进度

见 [docs/progress.md](docs/progress.md)。未通过独立验收的知识点不标记为“已掌握”。
