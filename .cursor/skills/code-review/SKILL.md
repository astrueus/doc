---
name: code-review
description: >-
  Reviews Go/Beego/MCP code in this doc repository against project-standards.
  Use when reviewing pull requests, examining diffs, git changes, or when the
  user asks for a code review or 代码审查. Do not use for writing features
  or implementation docs.
---

# Code Review

只审查用户点名的文件，或当前改动。不扩大范围，不改代码，除非用户接着说改。

按 `@project-standards.mdc` 审查。协作约定见 [AGENTS.md](../../../AGENTS.md)。范围纪律见 `@change-scope.mdc`。

范围：用户指定，否则当前文件或 `git diff`。分层对错以项目执行标准为准；不要把存量 `model.Find*` 直调在无关改动里全部标成 Critical。

## 依赖方向

```text
router → controller / mcp → repository → model
```

`repository` 不依赖 controller、mcp、Beego `web.Context`。`model` 不引用 controller / mcp / repository。`pkg/` 新建代码不要 import `internal/`。

## 按改动到的层检查

没改到的层跳过。

**controller**

- HTTP 编解码与鉴权入口；不写 SQL，不把一段才能看完的业务堆在 handler 里
- JSON 为 `errcode` / `message` / `data`
- 不留 `fmt.Print` 调试

**router**

- 路由只写在 `internal/router/`

**repository**

- 有 Repo 的域，新查询补 Repo，不要扩大 `model.Find*` 直调
- 禁止拼接 SQL；LIKE 用 `pkg/sqltil.EscapeLike`

**model**

- 不引用 controller / mcp / repository

**cache**

- 经 `internal/cache.Cache`，不要新引入 `beego/cache`

**mcp**

- 错误 JSON 用 `code` / `message`（不要用 Web 的 `errcode`）
- stdio 占用 stdout，日志走 stderr

**migrate / 配置**

- 新迁移版本号必须大于已有版本；不要提交 `conf/app.conf`、Token、`.env.release`

## 反馈

按严重程度列。每条写清文件、问题、依据。没有问题就写「未发现问题」。不重写整个文件。

- **Critical**：正确性、安全、未确认的契约/鉴权、新的反向依赖或 SQL 拼接
- **Suggestion**：可维护性、测试不足
- **Nice to have**：命名统一等

```markdown
- **Critical**：`internal/mcp/tools_write.go` MCP 工具新增必填字段未确认（决策确认）。
- **Suggestion**：`internal/model/Document.go` 新查询写在 model 上，建议补 Repo 方法（项目执行标准）。
```
