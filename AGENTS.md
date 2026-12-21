# AI / Agent 协作约定

本文件是仓库级约定，供 Cursor、Claude Code、Codex、Copilot 等工具与人工协作者共同遵循。工具专用入口（如 `.cursor/rules/`、`CLAUDE.md`）应指向本文，避免多处全文复制后漂移。

## 语言：简体中文

本仓库面向中文协作。写**文档、注释、提交说明**以及与用户沟通时，默认使用**简体中文**。

### 必须用中文

- 用户可见说明、`docs/**`、`.docs/**`、CHANGELOG、执行计划等 Markdown
- Go / 前端等源码中的**包注释、导出符号注释、关键说明**
- `git commit` 的标题与正文（说明「为什么」）

### 可以保留英文

- 标识符、包路径、配置键、协议字段、第三方库名
- 日志里的稳定机器字段名（如 `level`、`caller`）
- 对外协议 / API 若已规定英文，从其规定

### 示例

```text
# ❌ 提交说明
fix(round4): polish zap console UX and session login filter

# ✅ 提交说明
fix(round4): 修复日志控制台体验与 Session 登录过滤器误判
```

```go
// ❌
// MemberIDFromSession extracts member id from session value.

// ✅
// MemberIDFromSession 从 session 值中解析成员 ID。
```

新增或改动注释 / 文档时：不要为了「国际化注释」改回英文；与周围已有中文风格保持一致。

## 文档输出目录

生成、整理、导出 Markdown/说明类文档时，按以下顺序决定目标目录（相对仓库根）：

1. **仅存在 `.docs`** → 写入 `.docs/`
2. **仅存在 `docs`** → 写入 `docs/`
3. **两者都不存在** → **自动创建 `.docs/`**，再写入其中
4. **两者都存在** → 询问用户放到哪个目录（提问方式见「决策确认」），**等用户确认后再写文件**

### 约束

- 用户已明确指定路径时，以用户指定为准
- 不要把业务文档默认写到项目根目录或随意子目录
- 目录检测以仓库根为准（存在即为目录存在，不必非空）

### 篇幅与拆分

单篇可能过长、难以阅读或评审时，在已选定的输出根目录下**按主题拆成子目录 + 多篇 Markdown**，不要写成一篇巨文。

- 按独立主题 / 章节拆分，不要无意义切成碎片
- 子目录内用 `README.md`（或索引）串阅读顺序与文件职责
- 用户指定了单一路径且明确要求不分文件 → 以用户为准
- 是否拆分、怎么拆有多种合理解法且影响后续维护 → 先按「决策确认」询问

本仓库当前仅有 `docs/`，因此默认写入 `docs/`。

## 改动范围

用户限定范围或声明「已手动完成」时，按字面遵守，不要为完整而扩改。权威全文见 `.cursor/rules/change-scope.mdc`。

- 「只改这个文件 / 仅改某方法 / 只处理 MCP」→ 只动指定范围
- 「表 / 迁移 / 路由我已加好」→ 不要再生成或覆盖
- 实现功能时，不要因为方案里写了迁移或发版就自行执行 `doc migrate`、发版脚本或 `git commit` / `push`。用户明确说「跑 migrate」「提交」「合入」，或执行 `/ship` 时，才做对应动作

## 个人知识库

MCP `user-personal-kb`（也常见为 doc-remote）是个人或远程知识库，不是本仓库 `docs/`。用户未明确说「知识库 / 远程文档」时，不要调用该 MCP，也不要把实施文档写进去。细则见 `.cursor/rules/personal-kb.mdc`。

## 项目执行标准

写代码时看 `.cursor/rules/project-standards.mdc`。新功能先出实施文档：`.cursor/skills/impl-doc/`（落盘 `docs/{预定版本}/p{两位序号}-{短名}/`）。第一轮只出 README 和口径，存疑拍板后再写方案；接口说明须用户点名才写。代码审查：`.cursor/skills/code-review/`。

## 测试

白名单包一键跑测（权威脚本在 `deployments/scripts/`）：

```bash
make test    # 或 just test
bash deployments/scripts/test.sh
```

Windows：`just test` 或 `powershell -File deployments/scripts/test.ps1`。  
覆盖率门槛见 `docs/round-5/coverage-baseline.txt`；CI 为 `.github/workflows/test.yml`。

## 开发启动

本地调试用 `go run`（不落盘 `doc` / `doc.exe`，不加热重载）。权威脚本会设 CGO，并固定 `--dir` 为仓库根：

```bash
make run           # 或 just run
make run ARGS=install
just run install
```

Windows：`just run` 或 `powershell -File deployments/scripts/run.ps1`。不要用裸 `go run ./cmd/doc`（工作目录会落到临时目录）。

## 决策确认

影响对外契约、鉴权、数据或生产配置时先确认；小改动直接做。  
提问：优先用可点选的选项工具（Cursor 为 AskQuestion）；不可用则改用同类工具；都没有则用文本列出——**问题用序号，选项用 A/B**（写清差异，必要时附少量代码），等确认后再做。方案对比不清楚时，提供「先对照代码/示例再决定」选项。  
冲突裁决与提问细则见 `.cursor/rules/decision-confirm.mdc`。

## 功能分支保留

用户确认把功能分支合入 `master` 之后：

- **不要立刻删除**该功能分支（本地与远程都先留着）。
- 按合入时间大约保留最近 **3** 条已合入的功能分支；再合入第 4 条时，列出最旧的一条请用户确认后再删。
- 未合入、或用户明确要求保留的分支不要当「可删的第 4 条」。

细则与命令见 [docs/release/git-workflow.md](./docs/release/git-workflow.md) §8.4。Agent 未获用户确认合入前，仍不得自行 `commit` / `push` / 合 `master`。

## 相关入口

| 路径 | 用途 |
|------|------|
| `AGENTS.md`（本文） | 跨工具权威约定 |
| `CLAUDE.md` | Claude Code 等入口，指向本文 |
| `.cursor/rules/chinese-communication.mdc` | 中文表达（Cursor 摘要） |
| `.cursor/rules/doc-output-location.mdc` | 文档输出目录（Cursor 摘要） |
| `.cursor/rules/decision-confirm.mdc` | 决策确认（Cursor 全文） |
| `.cursor/rules/git-branch-retention.mdc` | 已合入功能分支保留约 3 条（Cursor 摘要） |
| `.cursor/rules/project-standards.mdc` | 项目执行标准（目录、分层、编码） |
| `.cursor/rules/change-scope.mdc` | 改动范围纪律（Cursor 全文） |
| `.cursor/rules/personal-kb.mdc` | 个人知识库边界（Cursor 全文） |
| `.cursor/skills/impl-doc/` | 先文档后代码（`docs/{版本}/p{两位序号}-{短名}/`；第一轮只出口径） |
| `.cursor/skills/code-review/` | 按执行标准做代码审查 |
