# Changelog

## Unreleased / Round 5

其余任务：T14 见 [round-5-execution-plan.md](docs/round-5/round-5-execution-plan.md)；T16 联邦登录见 [2.4.x/p01-federated-auth](docs/2.4.x/p01-federated-auth/)；日志规范见 [2.4.x/p03-logging](docs/2.4.x/p03-logging/)；Vite / 搜索等见 [round-6-execution-plan.md](docs/round-6/round-6-execution-plan.md)。已交付项见 **2.3.0**～**2.4.3**。

## 2.4.3 — 2026-12-23

无 Breaking，无数据库迁移。旧配置不改也能启动，直接替换发布包即可。

> 日志文件名有变化：不再写 `runtime/logs/log.log`，改为按日期写 `{前缀}-YYYY-mm-dd.log`（默认 `error-YYYY-mm-dd.log` 与 `app-YYYY-mm-dd.log`）。若有运维脚本或采集器盯着 `log.log`，升级前改成新文件名。升级前的 `log.log` 不会自动迁移或删除。新配置项见 `conf/app.conf.example` 的 `[log]` 段，设计与验收见 [2.4.x/p03-logging](docs/2.4.x/p03-logging/)。

### Added

- 日志：可用 `log_file_split`、`log_file_merge` 决定哪些级别单列、哪些合并（`|` 分组，可写 `前缀:级别`）；同一天写满 `log_maxsize` 后按 `.1`、`.2` 切分；超过 `log_compress_after` 天（默认 7，0 不压缩）的旧日志打成 `YYYY-mm-dd.zip`

### Changed

- 日志：一律按本地日期写入 `{前缀}-YYYY-mm-dd.log`，删除 `log_daily`；未配置 `log_maxdays` 时默认保留天数由 7 天改为 30 天；`log_maxlines` 标注为不生效
- 日志：导出转换、发信、复制文件等原先打到 stdout 的运行期输出，改为写入日志文件
- 日志配置无效（如分流前缀重复）时启动直接失败，并在终端说明原因

### Fixed

- 日志：去掉 SMTP 配置、项目令牌、SessionId 等敏感输出，令牌打码，未登录请求只记路径
- 日志：退出前刷新异步日志，避免丢最后几行；配置热重载不再泄漏日志文件句柄

## 2.4.2 — 2026-12-22

无 Breaking。应用行为与 2.4.1 兼容，配置无需改动，无数据库迁移，直接替换发布包即可。

> HTTP MCP 前面若有反向代理，注意代理自身的请求体上限（如 nginx `client_max_body_size` 默认 1MB），需放宽到 4MB 以上，否则 `upload_asset` 传 Base64 图片会被代理拒绝。

### Added

- MCP 新增 `upload_asset`：把正文演示图或项目封面保存到本站，返回本站地址（公网 `url` 或 `content_base64` 二选一；png / jpeg / gif，上限 2MB）。正文图至少 Editor，封面需创始人或项目管理员。封面可用 `fit` 选择完整保留并留白（缺省 `contain`）或居中裁剪铺满（`cover`）。设计与验收见 [2.4.x/p02-mcp-upload-asset](docs/2.4.x/p02-mcp-upload-asset/)

### Changed

- HTTP MCP 请求体上限由 1MB 放宽到 4MB，超限返回 HTTP 413（原先超出 1MB 的请求会被截断后解析失败）

### Fixed

- 换项目封面（Web 与 MCP）删除旧文件前，先检查是否仍有其它项目引用同一封面；复制项目会共用封面路径，此前原项目换封面会让副本封面失效

## 2.4.1 — 2026-12-21

无 Breaking。应用行为与 2.4.0 兼容，配置无需改动，直接替换发布包即可。

### Fixed

- 打开未加入的项目时，「查询用户项目角色出错 -> … no row found」不再以 Error 级别输出（无角色属正常结果，权限判定不变）

### Changed

- 移除未使用的 `github.com/gomodule/redigo` 依赖

## 2.4.0 — 2026-12-21

> **Breaking（缓存）**：文档 / 博客 / MCP Token 缓存改为 Aside（键前缀 `doc:v1:`）。旧 `Document.Id.*` / `blog-id-*` / `mcp:tok:` 不再命中，升级后首批请求回源数据库，随后自动预热。`cache=true` 时走 `cache_mode`（默认 `local`，不强制 Redis）；`cache_provider` 不再初始化 beego 业务缓存。升级前对照 `conf/app.conf.example` 补 `cache_mode` 等 Aside 配置；无需清 session、无需改 `DOC_*` 既有变量。

### Added

- T12-a / T12-b：Aside 缓存内核（Ristretto L1 + Redis L2，`local` / `redis` / `chain` 三种拓扑）、Tag 失效与跨实例 PubSub L1 失效

### Changed

- CI 测试闸改到 `.github/workflows/test.yml`（GitHub Actions）；删除 `.gitea/`（私人 Gitea 仓跑不了 Actions）
- T12-c：Document / Blog 读路径接入 Aside，去掉 model 内旧缓存路径
- T12-d：MCP Token 走 `GetOrLoad`；启动不再初始化 beego 业务缓存（`cache_provider` 可忽略）

### Fixed

- 博客缓存未命中不再以 Error 级别输出「读取缓存失败 -> cache does not exist」（随旧缓存路径一并移除）

## 2.3.2 — 2026-08-28

无 Breaking。应用行为与 2.3.1 兼容；本版补开发启动入口、内部读路径重构，以及 example 去掉硬编码密钥。生产升级无需清 session。

### Added

- 开发启动：`just run` / `make run`（权威脚本 `deployments/scripts/run.sh` / `run.ps1`，`go run` 且固定 `--dir` 为仓库根；不加热重载）

### Changed

- T8：`BookResult` / `DocumentSearchResult` / `AttachmentResult` / `CommentResult` / `DocumentHistorySimpleResult` / `ConvertBookResult` / `BlogResult` 迁入 `internal/dto/`；查询进 Repo。`SelectMemberResult` 暂留 model（选择器查询仍在 Team/Itemsets）
- T9：MCP 读路径（get/tree/search/list_books/authz/token）与 Web 文档 `Content` 读走 Repository；导出改为 `repository.ConvertBook` / `ExportBookMarkdown`。本轮未建 `internal/service/`
- T8/T9 迁入 `repository` 后重测覆盖率基线为 22.5%（原 28.5% 是搬家前的分母）；补 tx / Book.Find / Member.Find 等单测。`book_query` / `book_export` 等大段仍无测
- example / 演示文案去掉硬编码密钥：`beegoserversessionkey`、`http_login_secret`、`ldap_password`、`db_password` 仅走 `DOC_*`；删除未引用的 `internal/thirdparty/ldap` 演示代码

## 2.3.1 — 2026-08-19

无 Breaking。应用行为与 2.3.0 相同；本版补部署脚本与文档，供 Spug 按 Tag 下 Release 包（含常规发布保留历史版本）。

### Added

- Spug 自定义发布前置脚本 `deployments/spug/spug_pre.sh`
- Spug 常规发布：`spug_strip.sh`（代码迁出后）/ `spug_unpack.sh`（应用发布前）；说明见 [deploy-spug-standard.md](docs/deploy-spug/deploy-spug-standard.md)

### Fixed

- `spug_run.sh`：权威配置固定为 REPO 的 `app.conf`；纠正 uploads 套娃软链

### Changed

- Gitea Release 标题改为小写 `doc`，与包名一致

## 2.3.0 — 2026-08-18

> 从 `v2.2.1` 升级到本版请先读下面两条 Breaking，再部署 Release 附件。  
> ⚠️ **Breaking（环境变量硬切）**：`MINDOC_*` **不再兼容**，一律改为 `DOC_*`（监听为 `DOC_ADDR` / `DOC_PORT`；邮件过期为 `DOC_MAIL_EXPIRED`；部署同步为 `DOC_SYNC`）。完整对照见 [docs/round-5/round-5-env-mindoc-to-doc.md](docs/round-5/round-5-env-mindoc-to-doc.md)。  
> ⚠️ **Breaking（默认标识）**：`app_key` 默认 `doc`、`sessionname` 默认 `doc_id`、`cache_redis_prefix` 默认 `doc::cache`。升级须**清空 session 存储**，并视为旧「记住我」cookie / 旧 Redis 前缀缓存失效。

### Added

- MCP T5：`create_book` / `update_book`（元数据最小集，无删书、无封面）
- MCP：`create_document` 支持 `if_exists=update`、可选 `auto_release`（默认不发布，不读项目自动发布开关）
- MCP：`get_document` 按 Unicode 字符截断；`search_document` 返回 `book_identify` / `doc_identify`

### Changed

- 配置 example、docker-compose、sync 脚本、README：环境变量前缀切至 `DOC_*`
- `internal/config` 默认 `app_key` / `sessionname` / Redis 前缀与 example 对齐为 `doc*`
- T15：根目录 `scripts/` 全迁 `deployments/scripts/`；根目录用 `Makefile` / `justfile` 作快捷入口
- T7：新增 `deployments/scripts/test.sh` / `test.ps1`、覆盖率基线、`.gitea/workflows/test.yml` 白名单硬闸
- T2：ORM/分层评估结论入库（本轮维持 beego/orm + 扩 Repo；Round 6+ 既定 ① data → ② biz）

## Unreleased / Round 4

> ⚠️ **Breaking（T6 Session）**：升级后需**清空 session 存储**（file/redis 等 SessionProvider 目录或键），并视为旧「记住我」cookie 失效；用户需重新登录。  
> Session 现仅存 `member_id`；cookie remember 改为 msgpack（`pkg/gob` 实现已换，包名保留）。

### Changed

- 日志：`uber-go/zap` + Lumberjack，经 beego/logs shim 转发；MCP stdio 仍禁 stdout（仅文件 / 可选 stderr）
- 日志体验：默认 `log_level=Info`（旧默认 `Alert` 会被 zap 滤掉 Info）；stderr 固定 beego 风格可读格式（保留颜色），文件默认 json 且剥离 ANSI；shim 使用 `[file:line]`
- Session：不再 gob 序列化整份 `Member`
- 修复：`FilterUser` / 登录页仍按 `model.Member` 断言 Session，T6 只存 `member_id` 后编辑等操作会误跳登录；统一用 `auth.MemberIDFromSession`
- 前端 P1：移除 IE shim / 条件注释；常用静态资源 `cdnjs` 补 `"version"`
- 测试（T10）：补 `pkg/*`、`internal/errs`/`auth`/`logging`/`i18n` 单测；见 `docs/round-1-4/round-4-coverage.md`
- i18n（T5）：移除 `beego/i18n`，新增 `internal/i18n`（保留 `conf/lang/*.ini` 与 `Tr`/`IsExist`/`SetMessage` API）
- Repository（T2）：新增 `internal/repository`（Document/Book/Member）；MCP 写工具乐观锁改走 `DocumentRepo`

## Unreleased / Round 2

> ⚠️ **Breaking**：从旧版本升级到 Round 2 必须**清 session + 清 `runtime/cache/`（及旧 `cache/`）**，用户需重新登录。  
> 步骤见 [docs/round-1-4/upgrade-round-2.md](docs/round-1-4/upgrade-round-2.md)。

### Changed

- 项目布局改为 `cmd/` + `internal/` + `pkg/` + `web/` + `conf/` + `deployments/`
- `conf/app.conf` 按 `[section]` 分组；增加强类型 `config.Config` 与可选 `.env`
- 配置目录由短暂使用的 `configs/` **改回 `conf/`**，对齐 Beego 默认路径，消除启动期 `open conf/app.conf` 噪音
- 路由按域拆分；文档编辑 / 对比 / 模板列表从 `/api/*` 迁到 `/book/*`
- 中间件去重并显式 `middleware.Register()`
- 根目录 `converter/` / `graphics/` / `mail/` 收入 `internal/` 或 `pkg/`；运行时缓存统一 `runtime/cache/`

### Added

- 预留 `internal/mcp/`、`internal/dto/mcpdto/`（Round 3 实现）
