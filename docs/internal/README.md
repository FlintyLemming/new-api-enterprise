# internal-custom 台账

内部长期分支 `internal-custom` 的改动总台账。每一条内部 patch 都在 `patches/` 下有一份详情文档，本文件是索引和流程约定。

## 当前基线

2026-12-20 同步至 `v1.0.0-rc.53`（`014325359`），合并提交 `d95c1f719`，详见下方 [rc.53 同步记录](#2026-12-20-同步上游-v100-rc53)。合并前本地与 `enterprise/internal-custom` 一致（`1571f2e9f`），备份为 `backup/internal-custom-before-rc53-20261220`；本地 `main` 与 `internal-custom` 已快进推送至 `enterprise`，在 `397c777d4` 打轻量 tag `v1.0.0-rc.53-internal.20261220` 触发 CI 构建镜像并上线 8850，见[部署台账 §31](patches/2026-08-15-langfuse-local-deployment.md#31-2026-12-20-v100-rc53-同步镜像构建与上线)。

上一基线：2026-11-28 同步至 `v1.0.0-rc.52`（`04dfcbb71`），合并提交 `87801a81a`，详见下方 [rc.52 同步记录](#2026-11-28-同步上游-v100-rc52)。2026-12-01 合入 embedding 响应补 `model` 修复 `fix/embedding-response-model`（合并提交 `7c99f406c`，未同步上游），打 tag `v1.0.0-rc.52-internal.20261201` 构建镜像并上线 8850，见[部署台账 §26](patches/2026-08-15-langfuse-local-deployment.md#26-2026-12-01-embedding-响应补-model-修复上线)。2026-12-03 合入提交时即完成的任务记录用时与首字 `fix/sync-task-log-timing`（合并提交 `aa7a2bda9`，未同步上游），记为 `fix/log-duration-ms` 的扩展，见 [patch 详情](patches/fix-log-duration-ms.md#2026-12-03-扩展提交时即完成的任务记录用时与首字)；同日打 tag `v1.0.0-rc.52-internal.20261203` 构建镜像并上线 8850，见[部署台账 §27](patches/2026-08-15-langfuse-local-deployment.md#27-2026-12-03-同步任务日志用时与首字上线)。同日合入提交时即成功的任务把 `input_tokens` / `output_tokens` 写进日志 Token 列 `fix/sync-task-log-tokens`（合并提交 `b9da8f370`，未同步上游），打 tag `v1.0.0-rc.52-internal.20261203.2` 构建镜像并上线 8850，见[部署台账 §28](patches/2026-08-15-langfuse-local-deployment.md#28-2026-12-03-同步任务日志-token-列上线)。 2026-12-10 给高级自定义渠道 43 / 44 / 45 加原生 `/v1/responses` 路由（只改渠道配置，未换镜像），见[部署台账 §29](patches/2026-08-15-langfuse-local-deployment.md#29-2026-12-10-渠道-43--44--45-开启-v1responses)。2026-12-20 合入关键接口限流桶拆分与前端 429 修复 `fix/split-critical-rate-limit`（合并提交 `e9be81fa8`，未同步上游），打 tag `v1.0.0-rc.52-internal.20261220` 构建镜像并上线 8850，见[部署台账 §30](patches/2026-08-15-langfuse-local-deployment.md#30-2026-12-20-拆分关键接口限流桶与前端-429-修复上线)。

上一基线：2026-11-09 同步至 `v1.0.0-rc.49`（`48a6c87f9`），合并提交 `c334b1f5e`，详见下方 [rc.49 同步记录](#2026-11-09-同步上游-v100-rc49)。合并前本地与 `enterprise/internal-custom` 一致（`f475dbbb8`），备份为 `backup/internal-custom-before-rc49-20261109`；本地 `main` 快进至该 tag。随后 `7bbbaf593` 让版本 tag 构建同时推 `:internal-custom` 镜像，不再使用同名 git tag 与 Release（见 rc.49 记录「浮动镜像 tag」）。同日打 tag `v1.0.0-rc.49-internal.20261109` 并部署到 8850，见[部署台账 §21](patches/2026-08-15-langfuse-local-deployment.md#21-2026-11-09-rc49-镜像构建与上线)；`deepseek-flash` / `llm-prime` 表达式随后加 `cc * 0` 维持缓存写入免费，见[部署台账 §22](patches/2026-08-15-langfuse-local-deployment.md#22-2026-11-09-deepseek-flash--llm-prime-表达式加-cc--0)。2026-11-12 合入渠道输出限速 `feature/channel-output-pacing`（合并提交 `5fe8ad1b7`），打 tag `v1.0.0-rc.49-internal.20261112` 并上线 8850，见[部署台账 §23](patches/2026-08-15-langfuse-local-deployment.md#23-2026-11-12-渠道输出限速上线)；同日新增 `slow` 分组和照渠道 44 复制的慢速渠道 45（50 tokens/s），见[部署台账 §24](patches/2026-08-15-langfuse-local-deployment.md#24-2026-11-12-慢速渠道-45-与-slow-分组)。2026-11-17 合入新用户默认订阅 `feat/new-user-default-subscription`（合并提交 `3ecec49fc`），打 tag `v1.0.0-rc.49-internal.20261117` 并上线 8850，见[部署台账 §25](patches/2026-08-15-langfuse-local-deployment.md#25-2026-11-17-新用户默认订阅上线)。

上一基线：2026-10-13 同步至 `v1.0.0-rc.44`（`633b4c5b1`，GitHub Latest release），合并提交 `04f2b55c5`，详见下方 [rc.44 同步记录](#2026-10-13-同步上游-v100-rc44)。合并前先把本地 `internal-custom` 快进到 `enterprise/internal-custom`（`f8775ede8`，含 2026-09-14 远端会话提交的重置卡持卡人用户名 `286e1bd2c` 与 GHCR 镜像发布 `556468079`），备份为 `backup/internal-custom-before-rc44-20261013`；本地 `main` 快进至该 tag。`internal-custom` 与 `main` 已推送到 GitHub `enterprise`；GitLab 未推送（本机没有可用的 GitLab SSH 凭据）。随后手动触发 GHCR 镜像构建，结果记在[部署台账 §13](patches/2026-08-15-langfuse-local-deployment.md#13-2026-10-13-rc44-镜像构建)。2026-10-15 已部署到 8850（`:internal-custom-20261013-bd8600f`），彩排、切换与验证见[部署台账 §14](patches/2026-08-15-langfuse-local-deployment.md#14-2026-10-15-rc44-镜像上线)。

2026-11-05 在基线上追加两项直接提交并上线 8850：对话内 system 消息内联开关 `62c9e13c8`（[部署台账 §15](patches/2026-08-15-langfuse-local-deployment.md#15-2026-11-05-对话内-system-消息内联开关上线)）与流式"完成后客户端断开"修复 `ea09002bc`（[部署台账 §16](patches/2026-08-15-langfuse-local-deployment.md#16-2026-11-05-流式完成后客户端断开误记-client_gone-修复上线)）。2026-11-06 在 `internal-custom` 上打 tag `v1.0.0-rc.44-internal.20261106` 触发 tag 构建，见[部署台账 §17](patches/2026-08-15-langfuse-local-deployment.md#17-2026-11-06-打-tag-v100-rc44-internal20261106)。2026-11-09 追加中国大陆节假日计价 `d4e7f7c18`，打 tag `v1.0.0-rc.44-internal.20261109` 并移动浮动 tag `internal-custom`，8850 当前运行 `:internal-custom`（revision `446695161`），见[部署台账 §19](patches/2026-08-15-langfuse-local-deployment.md#19-2026-11-09-中国大陆节假日计价上线)。

更早基线：2026-09-09 同步 `v1.0.0-rc.36`（合并提交 `a72e8c116`，见 [rc.36 同步与数据库验证记录](sync-rc36-2026-09-09.md)），8850 环境此前运行 `new-api:rc36-e6b8fc10d`（[部署台账 §11](patches/2026-08-15-langfuse-local-deployment.md#11-2026-09-12-重置卡--缓存统计口径镜像上线)）。

## 分支模型

| 分支 | 远端 | 定位 |
| -- | -- | -- |
| `main` | `upstream`（github.com/QuantumNous/new-api） | 上游镜像，**不放任何内部改动**，只做快进同步 |
| `internal-custom` | `enterprise`（github.com/FlintyLemming/new-api-enterprise） | 内部部署实际使用的分支，= `main` + 若干 patch 分支的 merge |
| `<type>/<topic>` | 视情况 | 单个改动的开发分支，从 `main` 切出 |

`docs/internal/` 这个目录只存在于 `internal-custom`。要提给上游的分支一律从 `main` 切，台账目录自然不会出现在 PR diff 里。

## 状态取值

| 状态 | 含义 | 后续动作 |
| -- | -- | -- |
| `internal-only` | 内部专用，不打算提上游 | 长期保留，每次同步上游后确认仍能干净合并 |
| `upstream-pending` | 已提 PR 或准备提 PR，等待上游处理 | 关注 PR 进展 |
| `upstream-merged` | 上游已收编 | 下次同步 `main` 后核对差异并移除内部副本，条目移入「已归档」 |
| `dropped` | 已废弃或回退 | 条目移入「已归档」，写明原因 |

## 生效中的 patch

| 分支 | 摘要 | 状态 | 上游 PR | 合入 commit | 合入日期 | 详情 |
| -- | -- | -- | -- | -- | -- | -- |
| `feature/langfuse-tracing` | 可选的 Langfuse OTLP 对话追踪导出（默认关闭） | `upstream-pending` | 未提交 | 线性合入，tip `8eb884f4` | 2026-08-16 | [详情](patches/feature-langfuse-tracing.md) |
| `feat/strip-claude-system-prefix` | 渠道开关：Claude→非 Claude 转换时剥离 Claude Code 计费头，保住前缀缓存 | `internal-only` | 未提交 | 线性合入，tip `a5dfe631` | 2026-08-17 | [详情](patches/feat-strip-claude-system-prefix.md) |
| `feat/exchange-key` | 内部应用用共享 SECRET 派生 per-user HMAC key 调 relay | `internal-only` | 未提交 | 线性合入，tip `e4d5ea76` | 2026-08-23 | [详情](patches/feat-exchange-key.md) |
| `feature/user-concurrent-ip-limit` | 每用户滑动窗口内并发客户端 IP 数限制（含白名单与每用户覆盖） | `upstream-pending` | 未提交 | 线性合入，tip `7ddc7866` | 2026-08-24 | [详情](patches/feat-user-concurrent-ip-limit.md) |
| `fix/log-duration-ms` | 日志总耗时毫秒精度：`other.duration_ms` + 前端回退 `use_time`（含 2026-12-03 `fix/sync-task-log-timing`：提交时即完成的任务记录用时与首字） | `upstream-pending` | 未提交 | `0da33748`；`aa7a2bda9` | 2026-09-01；2026-12-03 | [详情](patches/fix-log-duration-ms.md) |
| `feat/subscription-reset-card` | 订阅重置卡：管理员发卡、用户自助清零当前周期用量（含 2026-09-14 持卡人用户名列） | `internal-only` | 未提交 | 线性合入，tip `496f1674e`；`fcf8e49a1` | 2026-09-12 | [设计](../superpowers/specs/2026-09-11-subscription-reset-card-design.md) |
| `feature/usage-stats-cache-caliber` | 用量统计 `prompt_tokens` 缓存口径全局归一化开关（不影响计费） | `internal-only` | 未提交 | `e6b8fc10d` | 2026-09-12 | [设计](../superpowers/specs/2026-09-09-usage-stats-cache-normalization-design.md) |
| —（直接提交） | 镜像发布 workflow 改推本仓库 GHCR；版本 tag 构建同时推浮动镜像 `:internal-custom` | `internal-only` | 不适用 | `556468079`；`7bbbaf593` | 2026-09-14 | [部署台账 §12](patches/2026-08-15-langfuse-local-deployment.md#12-2026-09-14-镜像发布改走-ghcr重置卡持卡人用户名) |
| —（直接提交） | 渠道开关：Claude Messages 对话内 system 消息内联为 `<system-reminder>`，保住 DeepSeek 等上游前缀缓存 | `internal-only` | 未提交 | `62c9e13c8` | 2026-11-05 | [详情](patches/feat-inline-claude-system-messages.md) |
| —（直接提交） | 流式：客户端在协议终止事件（如 `message_stop`）之后、上游 EOF 之前断开时按 `eof` 结束，不再误记 `client_gone` | `upstream-pending` | 未提交 | `ea09002bc`；rc.49 改写于 `c334b1f5e` | 2026-11-05 | [详情](patches/fix-stream-client-close-after-complete.md) |
| —（直接提交） | 计费表达式 `is_workday(tz)`：按小米节假日 API 同步的中国大陆节假日/调休日历判断工作日，用于峰谷计价 | `internal-only` | 未提交 | `d4e7f7c18` | 2026-11-09 | [详情](patches/feat-cn-holiday-workday.md) |
| `feature/channel-output-pacing` | 渠道输出限速：`output_tokens_per_second`（流式内存缓冲按速率下发）与 `output_pacing_non_stream`（非流式补足延迟），`OUTPUT_PACING_MAX_BUFFER_MB` 控上限 | `internal-only` | 未提交 | `5fe8ad1b7`（`93bbee5fd`） | 2026-11-12 | [部署台账 §23](patches/2026-08-15-langfuse-local-deployment.md#23-2026-11-12-渠道输出限速上线)（尚无独立 `patches/` 文档） |
| `feat/new-user-default-subscription` | 新建账号（含 SSO 自动建号）在建号事务内自动获得管理员设定的默认订阅套餐；订阅管理页「设置」按钮配置 | `internal-only` | 未提交 | `3ecec49fc` | 2026-11-17 | [详情](patches/feat-new-user-default-subscription.md) |
| `fix/embedding-response-model` | OpenAI 兼容 embedding 响应缺顶层 `model` 时用上游模型名补齐，修复 Dify 1.7.1 OpenAI-API-compatible 插件凭据校验 `invalid response` | `upstream-pending` | 未提交 | `7c99f406c`（`0f6c8e527`） | 2026-12-01 | [详情](patches/fix-embedding-response-model.md) |
| `fix/sync-task-log-tokens` | 提交时即成功的任务把结算后的 `input_tokens` / `output_tokens` 用量事实写进日志 `prompt_tokens` / `completion_tokens`，TypeSafe `jev-*` 日志的 Token 列不再是"-" | `internal-only` | 未提交 | `b9da8f370`（`96c9f7aaf`） | 2026-12-03 | [部署台账 §28](patches/2026-08-15-langfuse-local-deployment.md#28-2026-12-03-同步任务日志-token-列上线)（尚无独立 `patches/` 文档） |
| `fix/split-critical-rate-limit` | 将 `POST /api/user/auth/refresh`（`AR`）与 `GET /api/usage/token/`（`TU`）从 `CriticalRateLimit`（`CT`）拆出至独立 300/600s 限流桶；前端补齐 429 本地化、`Retry-After` 刷新冷却、fail-closed 守卫与停止 TanStack Query 429 重试 | `upstream-pending` | 未提交 | `e9be81fa8`（`bb4503681`） | 2026-12-20 | [部署台账 §30](patches/2026-08-15-langfuse-local-deployment.md#30-2026-12-20-拆分关键接口限流桶与前端-429-修复上线)（尚无独立 `patches/` 文档） |
| —（直接提交） | 内置请求插件 `image-budget`：请求内图片解码总量超限时，从最早的图片起成批换成文字说明，避免 vLLM `VLLM_MAX_MEDIA_REQUEST_DECODE_BYTES` 400 | `internal-only` | 未提交 | `9280d4d26` | 2026-12-22 | [部署台账 §33](patches/2026-08-15-langfuse-local-deployment.md#33-2026-12-22-图片总量预算插件上线)（尚无独立 `patches/` 文档） |

## 已归档

| 分支 | 摘要 | 归档原因 | 归档日期 | 详情 |
| -- | -- | -- | -- | -- |
| `feat/anthropic-messages-cache-usage` | Anthropic 客户端缓存用量口径 | `upstream-merged`：#7137 / #7170 默认扣除缓存并修正流式 usage；移除内部开关和转换实现 | 2026-09-09 | [详情](patches/feat-anthropic-messages-cache-usage.md) |
| `fix/oai-to-claude-tool-call-stream` | 末帧工具参数与重复 start 修复 | `upstream-merged`：#7137 / #7170 的工具状态机覆盖原修复，保留 3 个行为回归测试 | 2026-09-09 | [详情](patches/fix-oai-to-claude-tool-call-stream.md) |
| —（backport） | 异步任务退款时同步减少 `used_quota` | 上游已收编：同步 rc.30 时确认 `58d4e9bd3` 即合并 merge-base，语义一致无残留 | 2026-09-01 | [详情](patches/backport-6795-async-task-refund-used-quota.md) |

## 2026-12-20 同步上游 v1.0.0-rc.53

### 范围

- 上游 `v1.0.0-rc.52`（`04dfcbb71`）→ `v1.0.0-rc.53`（`014325359`）：43 个提交、261 个文件（`+9965/-2165`）；双方都改过的文件 63 个，其中 16 个冲突（Go 与仓库根文件 5：`go.mod`、`go.sum`、`middleware/auth.go`、`relay/relay_task_test.go`、`relaykit/dto/channel_settings.go`；前端 11：`channels` 抽屉/表单/类型 3 个、`mobile-card.test.tsx` 与 7 个语言文件），其余 47 个自动合并并逐项完成语义核对。
- 合并方式：基于 `internal-custom` @ `1571f2e9f` 建立备份分支 `backup/internal-custom-before-rc53-20261220`、快进本地 `main` 至 `v1.0.0-rc.53`，执行 `git merge --no-ff v1.0.0-rc.53`，合并提交 `d95c1f719`；同步完成 4 处合并后语义适配、在既有测试文件补充 5 个聚焦回归用例，并移除此前误入库的 3 个生成报告文件 `web/src/i18n/locales/_reports/{ja,ru,zh}.untranslated.json`。独立复核确认除这 3 个清理文件与新增 1 个测试文件改动外，其余全部内部补丁改动行计数与合并前逐文件一致。

### 逐项核对

| 内部改动 | 上游是否已有等价实现 | 冲突与适配 |
| --- | --- | --- |
| Langfuse 追踪（含 `cache_prompt_token_semantic`） | 无 | **部分适配**：`go.mod` / `go.sum` 采用上游 Go `1.26.12`、`brotli v1.2.7`、`klauspost/compress v1.20.2` 与 `golang.org/x/*` 升级并保留直接 OTel `v1.47.0` / `proto/otlp v1.11.0` / `protobuf v1.36.12` + `go mod tidy`；`controller/relay.go` 接入上游 `helper.StreamErrorData` 并移除其后提前 `return`（改为 `if/else`），保证流中错误/无输出豁免时 `langfuse.Finish` 必执行、不泄漏 capture 预算（补回归断言于 `controller/relay_langfuse_test.go`）；`channel_settings.go` 及前端渠道配置与 `no_charge_empty_failure` 取并集 |
| 剥离 Claude 计费头（`strip_anthropic_billing_header`） | 无 | `to_oai_chat_req.go` 无上游变动；`relaykit/dto/channel_settings.go` 及前端渠道抽屉/表单/类型与 `no_charge_empty_failure` 取并集 |
| Exchange Key | 无 | **部分适配**：`middleware/auth.go` 保留 `setupExchangeKey`，将 `TokenAuth()` 401（`MsgTokenInvalid`）与 `setupExchangeKey` 403（`MsgAuthUserBanned`）回调切换为上游 `abortTokenAuthMessage`（兼容 `#8434` 早期原生错误格式）并加 `if !c.IsAborted() { c.Next() }`，500 DB 错误保留 `abortWithOpenAiMessage`（补测试 `TestExchangeKeyAuthEarlyNativeErrorUsesPluginEnvelope`）；`controller/log.go` 的 `GetLogByKey` exchange-key 错误分支改为 `common.ApiError(c, err)` 脱敏（补测试 `TestGetLogByKeyRedactsNetworkErrorForExchangeKey`）；`controller/billing.go` 自动合并保留 `ContextKeyExchangeKey` 与 `common.PublicError` |
| 每用户并发 IP 限制 | 无 | **部分适配**：`router/plugin-router.go` 在上游 `#8616` 新增的 `jsplugin.RouteTypeRead` 路由链 `TokenAuth()` 后补挂 `middleware.UserIpLimit()`（补测试 `TestProductionPluginRouterEnforcesUserIpLimitOnReadRoute`）；`middleware/user_ip_limit.go` 的 Redis 错误分支对齐 `#8512`，新增 `requestCanceledByClient` 返回 HTTP 499（补测试 `TestUserIpLimitMiddlewareCanceledRequestReturns499`）；`model/user_auth_cache.go` 未变（缓存 schema 仍为 v3） |
| 日志毫秒耗时（`fix/log-duration-ms`，含 `fix/sync-task-log-timing`） | 无（上游仍用整秒，任务仍传 0） | `relay/relay_task_test.go` 取 import 并集（`"testing/iotest"` + `"time"`）并保留双方断言；`mobile-card.test.tsx` 保留文末双方测试用例；`relay_task.go`、`service/relay_error.go`、`service/task_billing.go` 及前端 `usage-logs/*` 自动合并无冲突；同步在 `README.md` 补齐 `fix/sync-task-log-timing` 说明 |
| 订阅重置卡 | 无 | `model/{main,subscription}.go`、`model/task_cas_test.go`、`pkg/jsplugin/host.go`、`pluginkit/host.go` 自动合并，`/reset-cards` / `reset-cards` 保留命名空间完整保留 |
| 用量统计缓存口径 | 无 | 后端 `service/text_quota.go`、`general_setting.go` 无上游变动；前端 `details-dialog.tsx` / `types.ts` 自动合并 |
| GHCR 镜像发布 + `:internal-custom` | 不适用（内部仓库发布） | 上游未改动 `.github/workflows/docker-*.yml` |
| 对话内 system 消息内联 | 无 | `relay/claude_handler.go` 自动合并（`InlineSystemMessages()` 在 `ConvertClaudeRequest` 前，`WaiveEmptyStreamFailure` 在 `DoResponse` 后）；`channel_settings.go` 及前端渠道配置与 `no_charge_empty_failure` 取并集 |
| 流式完成后客户端断开 | 部分（上游 `sr.Done()` 仍仅用于 Dify 与 Responses，Claude `message_stop` 仍只调 `MarkCompleted()`） | `relay/helper/stream_scanner.go` 自动合并 `MarkNoEvent` 与 `WithFirstResponsePredicate`；确认 0 事件流（`ResponseOutcome() == ""`）与 Claude/Bedrock 错误流（`HasErrors() == true` / `MarkFailed`）均不会误触发本地 `eof` 兜底分支 |
| 计费表达式 `is_workday(tz)` | 无 | `controller/misc.go`、`router/api-router.go`、`model/system_task.go` 自动合并；`pkg/cnholiday`、`pkg/billingexpr`、`service/holiday_calendar.go` 无上游变动 |
| 渠道输出限速（`feature/channel-output-pacing`） | 无 | `channel_settings.go` 及前端渠道抽屉/表单/类型与 `no_charge_empty_failure` 取并集；确认 `OutputPacer.Size()`/`Written()` 与 `CaptureWriter.Unwrap()` 配合 `MarkNoEvent`/`WroteAfterNoEvent`/`WaiveEmptyStreamFailure`/`StreamErrorData` 及 `controller/relay.go` defer LIFO 顺序无冲突 |
| 新用户默认订阅 | 无 | 确认 rc.53 无绕过 `User.Insert`/`InsertWithTx` 的新建号路径；`model/{user,subscription}.go`、`controller/user.go`、`router/api-router.go`、`common/log_text.zh-CN.json` 自动合并 |
| embedding 响应补 `model`（`fix/embedding-response-model`） | 无 | 上游在 `relay/channel/openai/relay-openai.go` 仅于 `OaiStreamHandler` 增加 `WithFirstResponsePredicate`，`OpenaiHandler` 的 `case types.RelayFormatEmbedding:` 未受影响，自动合并 |
| 同步任务日志补齐 Token 列（`fix/sync-task-log-tokens`） | 无 | 上游仅改 `service/task_billing.go` 的 `taskAdjustFunding`（切到 `SettleUserSubscriptionDelta`），`LogTaskConsumption` 未受影响；同步在 `README.md` 补齐缺失条目 |
| 拆分关键接口限流桶与前端 429 修复（`fix/split-critical-rate-limit`） | 无 | `AuthRefreshRateLimit` / `TokenUsageRateLimit` 复用 `rateLimitFactory`，自动继承 `#8512` 的客户端取消 499 行为；`router/api-router.go`、`middleware/rate-limit.go` 与 `middleware/rate_limit_test.go` 自动合并；前端 `web/src/lib/api.ts` 上游仅给 `getUserModels` 新增 `group?` 参数，无冲突 |
| 已归档三项 & 未编目清理 | — | 归档结论不变，`oai_chat/to_claude_messages_resp_test.go` 3 个回归测试继续通过；`.gitignore` 保留 `.worktrees/`；**遵循上游移除**误提交的 `web/src/i18n/locales/_reports/{ja,ru,zh}.untranslated.json`；七语前端语言文件按精确键并集合并（0 键冲突，保留上游 `#8571` `ru`/`vi` `Timing`、`#8498` `zh`/`zh-TW`/`ja` `Image`、`#8623` `zh` `Reset prices` 修订） |

### 部署注意

1. **数据库与自动迁移**：GORM 组与驱动版本不变，无新增表或列迁移。上游 `fc1800b39` 在 `model/main.go` 与 `model/database_error.go` 为四类数据库方言封装连接并注册 GORM 行级错误脱敏回调；`#8529`（`0d0d396f4`）将未完成任务查询改为 `status` 索引范围查询；`#8523`（`1c0b4d647`）新增 `SettleUserSubscriptionDelta`（`lockForUpdate` 事务内对超额结算封顶）；`db1ea6e96` 将个人用量统计 `SumUserUsedQuota` 严格按认证用户 ID 过滤；`#8537`（`464c58998`）改为同步更新用户额度 Redis 缓存并引入低余额提醒闩锁（`model/quota_reminder.go`）。已完成六引擎新建、原地升级与二次重启幂等矩阵验证（见下方「数据库矩阵」）；正式上线 8850 前仍须照例对生产 PostgreSQL 先做逻辑备份。
2. **认证安全与错误脱敏（OWASP ASVS 5.0.0）**：上游 `1e7d0932f`（参考 ASVS 5.0.0 2.4.1、6.3.8、6.5.1）加固账号邮件发送流开关、防邮箱枚举与 Turnstile 单次挑战刷新；`e9f1bef02` 将 Stripe 订单号绑定服务端创建的 Checkout Session；`fc1800b39` / `2802c7a9e` 统一脱敏 API 响应与落库诊断字段中的网络与数据库详情。本分支同步完成 `middleware/auth.go`（`abortTokenAuthMessage`）、`controller/log.go`（`common.ApiError`）与 `router/plugin-router.go`（`RouteTypeRead` 补挂 `UserIpLimit`）的适配，并补齐回归测试。
3. **流式计费、无输出退款与输出限速兼容性**：上游 `d05ada256` 新增渠道快捷选项「无输出失败不扣费」（`no_charge_empty_failure`，默认关闭）与无输出失败日志分类；`#8550`（`080997bf2`、`f895c2e77`）让 Claude/Bedrock 流式按实际送达客户端的输出决定重试与计费，已有输出后直接把上游错误写入当前流。`controller/relay.go` finalizer 已修正为不跳过 `langfuse.Finish`，并完成 `OutputPacer` 与 `stream_scanner` 的全链路交互核对，无竞争或顺序错乱。
4. **构建工具、依赖与其他上游变化**：根模块 `go.mod` 升至 Go `1.26.12`、`pluginkit/go.mod` 升至 Go `1.26.0`（本机验证工具链 `go1.27.2`），含 `brotli v1.2.7`（CVE-2026-111497）、`klauspost/compress v1.20.2` 与 `golang.org/x/*` 升级；前端 `oxlint` 随上游 `#8224` 升至 `1.93.0`；插件新增只读 GET 路由（`#8616`）、批量任务缺失 ID/原生错误格式（`#8434`）及并发环境变量 `PLUGIN_CONCURRENCY` / `PLUGIN_MAX_PARKED` / `PLUGIN_IDLE_POOL_SIZE`；自定义页脚 HTML 改走 `HtmlContent` 消毒渲染（`#8558`）；OpenAI Chat↔Responses 支持 `custom` 工具（`#8520`）；支持 `gpt-6.3-astra`（`#8613`）、游乐场 `/pg/` 路径归一化（`#8534`）、火山方舟模型获取（`#8306`）与 AstrLink 令牌一键导入。

### 验证

| 命令（仓库根目录，另有注明除外；工具链 `go1.27.2`、`bun 1.3.14`） | 结果 |
| --- | --- |
| `go build ./... && go vet ./...` | 通过（0 error） |
| `go test -count=1 ./...` | 通过（55 个有测试的包全部通过、37 个无测试包，0 失败，1m12s；未配置外部 MySQL/PostgreSQL DSN，数据库集成测试由下方矩阵覆盖） |
| `cd relaykit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test -count=1 ./...` | 通过（11 个测试包） |
| `cd tokenkit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test -count=1 ./...` | 通过（1 个测试包，0.414s） |
| `cd pluginkit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test -count=1 ./...` | 通过（1 个测试包，4.750s） |
| `go test -race -count=1 ./service/langfuse/...` | 通过（93.442s） |
| `go list -deps ./service/langfuse` 白名单检查 | 通过（0 越界依赖） |
| `gofmt -l <全部修改的 .go 文件>` | 通过（0 未格式化文件） |
| `cd web && bun install --frozen-lockfile` | 通过（1291 installs / 1366 packages，lockfile 不变） |
| `cd web && bunx tsgo -b`（本机 Bun 1.3.14 无 `bun check`） | 通过（0 error） |
| `cd web && bun run test` | 通过（259 个文件、3130 个用例，88.66s） |
| `cd web && bun run build` | 通过（Rsbuild v2.2.0，7.33s；产物 68127.9 kB / 68.1 MB，gzip 20942.9 kB / 20.9 MB） |
| `cd web && bun run i18n:sync` | 通过（七种语言均 8021 键、`missingCount=0`、`extrasCount=0`；生成后已清理 `_reports/`） |
| `cd web && ./node_modules/.bin/oxlint -c .oxlintrc.json <4 个改动前端文件>` | 3 个改动渠道文件 0 warning、0 error；`mobile-card.test.tsx:66` 有 1 个上游固有 error（`react(incompatible-library)` `useReactTable`，纯 `v1.0.0-rc.53` 随 `#8224` 升级 `oxlint 1.93.0` 后即存在）；全量 `bun run lint` 67 warning、302 error（上游基线） |

### 数据库矩阵

只使用本机新建临时隔离容器 `newapi-rc53-rehearsal-{mysql8,mysql57,pg17,pg15,pg96}`（`--tmpfs` 存储、仅绑定 `127.0.0.1` 随机端口）与 `/tmp/new-api-rc53-rehearsal/` 内的 SQLite 文件及两个 detached worktree（`wt-old` @ `1571f2e9f`、`wt-new` @ `d95c1f719`），未连接或触碰任何生产库或线上容器。`fresh ×2` 用合并版连续启动两次（`InitDB` → `authz.Init` → `CheckSetup` → `MigrateRetiredFrontendOptions` → `MigrateSensitiveWords` → `InitOptionMap` → `langfuseconfig.Reconcile` → `InitLogDB`）；`upgrade ×2` 先用 `1571f2e9f` 建库并写入代表性数据（含非 ASCII 用户名与 `concurrent_ip_limit` 3/-1、令牌、订阅套餐/用户订阅/2 张重置卡、含全部 5 个本地字段的 Anthropic 渠道设置 JSON、任务插件渠道与 `abilities`、`system_tasks`、全部 7 种状态的 `tasks`、本地二开选项与 5 个旧敏感词键、独立日志库 `duration_ms` 与 `admin_info.stats_normalization` 日志），再用 `d95c1f719` 连续升级两次；`legacy` 在三版 PG 上将 `idx_users_aff_code` 唯一索引替换为同名 UNIQUE 约束以模拟 pgloader 遗留；另编译真实 `new-api` 二进制（含 `web/dist`）在全部六引擎的全新库与升级库上各启动两次（共 24 次，`UPDATE_TASK=false`）验证 `GET /api/status` 返回 HTTP 200（`success: true`）且无 `[FATAL]` / `[ERR]` 日志。

| 引擎 | 实测版本 | fresh ×2 | `1571f2e9f` 升级 ×2 | legacy | 真实服务 `/api/status` ×2 |
| --- | --- | --- | --- | --- | --- |
| SQLite | 3.50.4（Go driver 实测） | 通过 | 通过 | — | 通过 |
| MySQL | 8.4.5 | 通过 | 通过 | — | 通过 |
| MySQL | 5.7.44 | 通过 | 通过 | — | 通过 |
| PostgreSQL | 17.9 | 通过 | 通过 | 通过 | 通过 |
| PostgreSQL | 15.17（匹配生产 `postgres:15`） | 通过 | 通过 | 通过 | 通过 |
| PostgreSQL | 9.6.24 | 通过 | 通过 | 通过 | 通过 |

每格检查：全部六引擎 run 1 与 run 2 完整 schema 元数据字节级一致，零丢失表/列/索引/约束（SQLite 39 表/482 列/159 索引；MySQL 8.4.5 与 5.7.44 主库 38 表/463 列/184 索引/67 约束、日志库 2 表/40 列/24 索引/3 约束；PG 17.9/15.17/9.6.24 主库 38 表/463 列/184 索引/42 约束、日志库 2 表/40 列/24 索引/2 约束）；全部本地数据、选项、`idx_system_tasks_type_id`、`MigrateSensitiveWords` 与独立日志库记录完好保留；PG 三版 `legacy` 均删除旧 UNIQUE 约束并重建唯一索引；`users.username`、`users.aff_code`、`tokens.key` 重复插入仍被拒；全部 rc.53 数据库新路径在六引擎均实测通过（`openDatabase` / `model/database_error.go` 在 `DB`/`LOG_DB` 的 `Exec`/`Scan` 错误脱敏且保留 `gorm.ErrRecordNotFound`；`unfinishedTasks` 索引范围查询返回精确 5 个未完成任务与 3 个超时任务；`SettleUserSubscriptionDelta` 正常扣减/超额封顶/退款/零下限；`SumUserUsedQuota` 按用户 ID 严格隔离与组合过滤；`PluginReadChannels`/`PluginReadSnapshot` 与 `GetSettledUserQuota`）。`TestMigrationSchemaStability` 在三组真实 DSN 组合（sqlite + MySQL 8.4.5 / PG 17.9 0.587s、sqlite + MySQL 5.7.44 / PG 15.17 0.456s、sqlite + MySQL 8.4.5 / PG 9.6.24 0.479s）全部通过且 0 跳过。MySQL 5.7.8 最小补丁版本仍未单独验证（同前四次记录，覆盖 5.7.44）。全部临时容器、worktree 与目录均已清理。

### 遗留与待确认

- 沿用 rc.52 既有遗留：Langfuse 不追踪 Responses WebSocket；`controller.Relay` panic 不退预扣；`TokenOrTaskArtifactAccessAuth` Bearer 回退未接 IP 限制；`controller/option.go` 两条中文提示；Claude 流尚未接入 `sr.Done()`；`feature/channel-output-pacing`、`fix/sync-task-log-tokens`、`fix/split-critical-rate-limit` 尚未建独立 `patches/` 详情文档。
- 本次同步尚未推送 `internal-custom` / `main` 至 `enterprise` 远端，也尚未打 tag 构建镜像或上线 8850，待确认后执行。

## 2026-11-28 同步上游 v1.0.0-rc.52

### 范围

- 上游 `v1.0.0-rc.49`（`48a6c87f9`）→ `v1.0.0-rc.52`（`04dfcbb71`）：65 个提交、618 个文件；双方都改过的文件 69 个，其中 23 个冲突（Go 与仓库根文件 12、前端 11，含 7 个语言文件与 `routeTree.gen.ts`），其余 46 个自动合并并完成抽查。
- 合并方式：基于 `internal-custom` @ `0db351004` 执行 `git merge --no-ff v1.0.0-rc.52`，合并提交 `87801a81a`；随后整合主工作区未提交的 3 个运维文档更新（含部署台账 §23–§25）。

### 逐项核对

| 内部改动 | 上游是否已有等价实现 | 冲突与适配 |
| --- | --- | --- |
| Langfuse 追踪（含 `cache_prompt_token_semantic`） | 无（上游 `#8271` 仅新增通用请求插件 `report` 钩子，无内置 Langfuse/OTLP 导出；`#8326` 仅升级间接依赖 `otel`/`otel/trace` 到 1.47.0） | `controller/relay.go` 整合 `requestplugin.Report`/`Ingress`/`Reply`（`defer requestplugin.Report` 最外层、`finishReply()` 在 `langfuse.EndAttempt` 前）；`go.mod` 直接 OTel 依赖组统一对齐到 `v1.47.0`；`providerplugin/chain.go:168` 走共享 `channel.DoRequest` 自动覆盖 `BeginAttempt`；前端 `langfuse-settings-section.test.tsx` 从 `happy-dom` 适配至 Vitest `jsdom` |
| 剥离 Claude 计费头（`strip_anthropic_billing_header`） | 无（`#8271` 内置 6 个请求插件均无此过滤） | `relaykit/dto/channel_settings.go` 与上游 `RequestPlugins` 取并集；`to_oai_chat_req.go` 无上游变动 |
| Exchange Key | 无（`#8271` 的 HMAC 仅用于插件工具库） | `service/quota.go` 的 `PreWssConsumeQuota` 按上游 `#8271` 改为返回 `(int, error)` 并更新 `service/exchange_key_quota_test.go:97`；`middleware/auth.go` `setupExchangeKey` 补齐 `GetUserCache` 返回 `gorm.ErrRecordNotFound` 时返回 401（对齐 `#8381`）；`exchange-key-settings-section.test.tsx` 适配 Vitest `jsdom` |
| 每用户并发 IP 限制 | 无 | `model/user_auth_cache.go` 未变（缓存 schema 仍为 v3）；全部 `TokenAuth` 路由与新增 provider plugin 链路均已覆盖；前端 `security/index.tsx` 与 `types.ts` 按上游 `#8271` 移除已退役的 `CheckSensitive*`/`SensitiveWords` 字段 |
| 日志毫秒耗时（`duration_ms`） | 无（`model/log.go` 与 `service/relay_error.go` 仍用整秒；`#8271` 的 `duration_ms` 仅属请求插件步骤与 report 钩子） | `service/relay_error.go` 采用上游抽出的 `RecordRelayErrorLog`，改为传 `time.Since(startTime).Milliseconds()`；`model/log.go` 自动合并 `ContextKeyConsumeLog` |
| 订阅重置卡 | 无 | `pkg/jsplugin/host.go` 与 `pluginkit/host.go` 补入保留路由命名空间 `/reset-cards` / `reset-cards`（通过上游新增的 `TestReservedRouteNamespacesCoverConsolePages` 与 `TestNewAPIReservedKeysMatchHostRoutes`）；`web/src/routeTree.gen.ts` 与上游 `/request-processing/` 取并集 |
| 用量统计缓存口径 | 无 | `service/text_quota.go`、`setting/operation_setting/general_setting.go` 无上游变动；`details-dialog.tsx` 自动合并 |
| GHCR 镜像发布 + `:internal-custom` | 不适用（内部仓库发布） | 上游未改 `docker-build.yml` / `docker-image-branch.yml` |
| 对话内 system 消息内联 | 无（`#8287` 仅做 DeepSeek `developer→system` 映射） | `relay/claude_handler.go` 自动合并 `requestplugin` 钩子；`channel_settings.go` 取并集 |
| 流式完成后客户端断开 | 部分（上游 `#7956` 的 `sr.Done()` 在 rc.50–rc.52 无新增接入，Claude `message_stop` 仍未接入） | `relay/helper/stream_scanner.go` 自动合并上游 `keepAliveWriter(c)`，保留内部 `eof` 兜底分支 |
| 计费表达式 `is_workday(tz)` | 无 | `model/system_task.go`、`controller/system_task_handlers.go`、`web/src/features/system-info/constants.ts` 与上游 `channel_balance` / `system_task_cleanup` / 节点同步任务取并集；`model/option.go` 删除已退役 `StreamCacheQueueLength`、保留 `cnholiday.OptionKey` |
| 渠道输出限速（`feature/channel-output-pacing`，本次补登） | 无 | `controller/relay.go` `StartOutputPacing` / `defer pacer.Close()` 位于 `defer requestplugin.Report` 之内、finalizer 之外；`OutputPacer` 位于 `c.Writer` 最底层，上层 `replyWriter`/`responseCapture`/`CaptureWriter`/`streamKeepAliveWriter` 均实现 `Unwrap()`，与上游 `keepAliveWriter(c)` 及 `writerFlushError` 兼容；`channel_settings.go` 与 `RequestPlugins` 取并集 |
| 新用户默认订阅 | 无 | `model/user.go` 上游 `00056f5db` 仅改邮箱精确匹配，未触及 `Insert`/`InsertWithTx`；`common/log_text.zh-CN.json` 三方合并 |
| 已归档三项 | — | 结论不变；`oai_chat/to_claude_messages_resp_test.go` 保留的 3 个回归测试继续通过 |

### 部署注意

1. **数据库与自动迁移**：GORM 组版本不变。上游 `#8271` 给 `system_tasks` 新增联合索引 `idx_system_tasks_type_id (type, id)`（`model/system_task.go:39-41`），并新增启动迁移 `model.MigrateSensitiveWords()`（将旧敏感词选项迁入 `request-filter` 请求插件实例并清理 5 个旧 option 键）。已完成 SQLite / MySQL / PostgreSQL 全量新建、原地升级与二次重启幂等矩阵验证（见下方「数据库矩阵」）；正式上线 8850 前仍须照例对生产 PostgreSQL 先做逻辑备份。
2. **上游 `pluginkit` 独立模块与保留键**：上游 `#8475` 将插件 API v1 拆为独立模块 `pluginkit/`；因新增了内部管理页 `/reset-cards`，已在 `pkg/jsplugin/host.go` 与 `pluginkit/host.go` 注册为保留命名空间/保留 key，后续升级 `pluginkit` 需保留此条目。
3. **OTel 依赖对齐**：直接依赖的 OpenTelemetry 组已从 `v1.44.0` 随上游 `#8326` 对齐至 `v1.47.0`；`service/langfuse` 全部单测与 `-race` 通过。
4. **其他上游变化**：提供商插件 / 请求处理插件 / 社区市场（`#8271`、`#8335`、`#8482`）、节点同步机制（`SyncTopic*`）、OpenAI Responses → Anthropic Messages 路由转换（`#8465`）、易支付 RSA 签名（`#8291`）、模型广场排序（`c27abf362`）、已删用户 API key 返回 401（`#8381`）、精确邮箱匹配防 collation 碰撞（`00056f5db`）、`HOST` 监听地址环境变量（`#8269`）、`moego v0.1.0-alpha.5`（含无 AVX CPU SIGILL 修复 `#8322`）。

### 验证

| 命令（仓库根目录，另有注明除外） | 结果 |
| --- | --- |
| `go build ./...`、`go vet ./...` | 通过 |
| `go test ./...` | 通过（57 个有测试的包全部通过；未配置外部 MySQL/PostgreSQL DSN） |
| `cd relaykit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test ./...` | 通过（11 个测试包） |
| `cd tokenkit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test ./...` | 通过 |
| `cd pluginkit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test ./...` | 通过 |
| `go test -race ./service/langfuse/...` | 通过（90.803s） |
| `go list -deps ./service/langfuse` 白名单检查 | 通过（无越界依赖） |
| `cd web && bun install --frozen-lockfile` | 通过（1231 个包，lockfile 不变） |
| `cd web && bun run test` | 通过（253 个文件、3054 个用例，82.26s） |
| `cd web && bun run build` | 通过（产物 68.1 MB / gzip 20.9 MB） |
| `cd web && bun run i18n:sync` | 通过（七种语言 `missingCount=0`、`extrasCount=0`；`_reports/*.untranslated.json` 已还原） |
| `cd web && ./node_modules/.bin/oxlint -c .oxlintrc.json <5 个改动前端文件>` | 通过（0 warning、0 error）；全量 `bun run lint` 报 146 error（上游固有基线，rc.49 纯上游为 152） |
| `cd web && bun check -b` | 本机 Bun 1.3.14 无 `check` 子命令且上游 `#6999` 未安装本地 `tsgo`，由 `bun run build`（Rsbuild）+ 全量 Vitest 覆盖（待 CI/高版本 Bun 复验） |

### 数据库矩阵

只使用本机临时隔离容器 `newapi-rc52-rehearsal-*`（`tmpfs` 数据、仅绑定 `127.0.0.1` 临时端口）与 `/tmp/new-api-rc52-rehearsal` 内的 SQLite 文件，未连接生产库或触碰线上容器。同一套检查程序分别编译为旧版 `0db351004` 与新版 `rc.52` 合并版两个二进制，并额外编译真实 `new-api` 服务端二进制在全新库与升级后库上各启动两次，验证 `GET /api/status` 返回 HTTP 200（`success: true`）且启动日志无 `[FATAL]` / `[ERR]`。`fresh` 用新版连续启动两次；`upgrade` 先用 `0db351004` 建库并写入代表性数据（含 5 个旧敏感词 option、全部本地二开 option、`users.concurrent_ip_limit`、`subscription_reset_cards`、含全部 5 个本地字段的渠道设置 JSON、`system_tasks` 行与独立日志库 `duration_ms` / `stats_normalization` 日志），再用新版连续启动两次（`InitDB` → `authz.Init` → `MigrateRetiredFrontendOptions` → `MigrateSensitiveWords` → `InitOptionMap` → `langfuseconfig.Reconcile` → `InitLogDB`）；`legacy` 在 PG 上将 `idx_users_aff_code` 唯一索引替换为同名 UNIQUE 约束以模拟 pgloader 遗留。

| 引擎 | 实测版本 | fresh ×2 | `0db351004` 升级 ×2 | legacy | 真实服务 `/api/status` ×2 |
| --- | --- | --- | --- | --- | --- |
| SQLite | 3.50.4（Go driver 实测） | 通过 | 通过 | — | 通过 |
| MySQL | 8.4.5 | 通过 | 通过 | — | 通过 |
| MySQL | 5.7.44 | 通过 | 通过 | — | 通过 |
| PostgreSQL | 17.9 | 通过 | 通过 | 通过 | 通过 |
| PostgreSQL | 15.17（匹配生产 `postgres:15`） | 通过 | 通过 | 通过 | 通过 |
| PostgreSQL | 9.6.24 | 通过 | 通过 | 通过 | 通过 |

每格检查：`system_tasks` 联合索引 `idx_system_tasks_type_id (type, id)` 在全部六引擎创建成功且 `GetLatestSystemTaskIDs` 正常；`MigrateSensitiveWords()` 删除全部 5 个旧敏感词键并在 `request_plugin_setting.instances` 生成唯一一条 `request-filter` 全局启用实例（保留 `forbidden-word-1\n敏感词二`，二次启动不重复）；全部本地二开表、字段、option、渠道设置 JSON、独立日志库记录完好保留；唯一约束重复插入仍被拒；两次启动完整 schema 元数据逐项一致且未丢失任何旧索引或约束；`TestMigrationSchemaStability` 在上述全部引擎上实际执行通过。MySQL 5.7.8 最小补丁版本未单独验证（同前三次记录，覆盖 5.7.44）。所有临时容器、临时 worktree 与临时目录均已清理。

### 遗留与待确认

- rc.49 既有遗留不变：Langfuse 不追踪 Responses WebSocket；`controller.Relay` panic 不退预扣；`TokenOrTaskArtifactAccessAuth` Bearer 回退未接 IP 限制；`controller/option.go` 两条中文提示；Claude 流尚未接入 `sr.Done()`；`feature/channel-output-pacing` 尚未建独立 `patches/` 详情文档。

## 2026-11-09 同步上游 v1.0.0-rc.49

### 范围

- 上游 rc.44 → rc.49：137 个提交、558 个文件；双方都改过的文件 72 个，其中 20 个冲突（Go 与仓库根文件 11、前端 9，含 7 个语言文件），其余自动合并。自动合并文件逐个比对了内部改动行数（合并前相对 rc.44、合并后相对 rc.49），除下面主动调整的文件外完全一致；`text_quota.go` / `tiered_settle.go` 变少是因为上游已有同样的 12h 缓存与 Claude 缓存写入处理，以及结构体重新对齐。
- 自动合并带来一处编译问题：`relaykit/.../to_claude_messages_resp_test.go` 双方都加了 `kitutil` import，删掉重复的一行。

### 逐项核对

| 内部改动 | 上游是否已有等价实现 | 冲突与适配 |
| --- | --- | --- |
| Langfuse 追踪 | 无 | `doRequest` 里 `langfuse.BeginAttempt` 放在上游新加的 `ContextKeyUpstreamRequestOrigin` 之后；`go.mod` 保留 OTel 1.44.0 直接依赖 |
| 渠道 `cache_prompt_token_semantic` | 无 | 见下方「计费」 |
| 剥离 Claude 计费头 / 对话内 system 消息内联 | 无 | 渠道抽屉保留两个开关；上游去掉了 passthrough 字段的「高级自定义渠道除外」条件，照上游 |
| Exchange Key | 无 | `GetOptions` 过滤条件并入上游新增的 `ResendKeyConfigured` |
| 每用户并发 IP 限制 | 无 | 上游 rc.45+ 给 Redis 用户缓存加了 `CacheExpiresAt` / `CacheMAC` 完整性校验；`ConcurrentIpLimit` 写入哈希（Lua `ARGV[15]`），带 JSON tag，所以被 MAC 覆盖。内部缓存 schema 仍为 v3，旧缓存因无 MAC 被拒后从数据库重建。任务插件协议路由改用上游 `RouteTaskPluginEndpoint`，`openai_video.retrieve` 的 `UserIpLimit()` 放在上游新加的原生任务查询转交之前；上游新增的插件原生路由在自动合并后的 `plugin-router.go` 里已带 `UserIpLimit()` |
| 日志毫秒耗时 | 无 | 错误日志保留毫秒，并接上上游新增的上游 URL 脱敏参数；CSV 导出测试两边用例都保留 |
| 流式完成后客户端断开 | 部分：上游 #7956 给 Responses / Dify 加了「完成事件写出后 `sr.Done()`、全部 goroutine 退出后再纠正取消」的机制，Claude `message_stop` 没有接入 | 见下方「流式」 |
| 订阅重置卡、用量统计缓存口径、节假日计价、GHCR 发布 | 无 | 自动合并，测试通过 |

### 计费（表达式计费与倍率计费都有变化）

1. 上游（#7965、94cc3ff09）：OpenAI 12 小时缓存写入有自己的价格（表达式变量 `cc12h`，倍率 `CacheCreationRatio12h`），没单独定价时按 `cc` 的 2 倍计；Claude 语义下缓存写入总量缺 5m/1h 拆分时，未标注部分按 5m 计；**表达式没有给 `cc` 单价时，Claude 语义的缓存写入现在按输入价并入 `p`**（此前不收费）。这一条直接影响 8850 上 Anthropic 语义、表达式里没写 `cc` 的模型，上线后这些请求的费用会上升。
2. `BuildTieredTokenParams` 保留内部 `promptTokensIncludeCache` 参数，分三支：Claude 语义（口径不含缓存）照上游；含缓存口径照上游 GPT 分支（含 12h）；**声明 `prompt_excludes_cache` 的非 Claude 渠道**与 Claude 语义保持一致：未定价的缓存读、缓存写都并入 `p`（此前只并缓存读），12h 写入未定价时按 2 倍并入 `cc`。`len` 不变。
3. 倍率计费（`text_quota.go`）：含缓存口径用上游的 12h 拆分；声明不含缓存的非 Claude 渠道同样按 12h 倍率单算。`hasBillableUsage` 除 Claude 语义外，也把「口径不含缓存且只有缓存用量」的请求算作可计费。
4. 测试：`TestBuildTieredTokenParams_PromptCacheInclusionFlag` 的「declared exclusive」用例改为缓存读写都并入（P=1300），新增「`cr` 有单价时只并入写入」（P=1100）；上游新加的 3 处测试调用补上口径参数（`!isClaude`）。

### 流式

内部 `ea09002bc` 原来在主循环的客户端断开分支里直接判断「响应已完成 → 记 eof」。这会抢在上游 #7956 的纠正逻辑之前，并把 Responses「完成事件还没写出客户端就断开」也记成 eof，上游 `TestOaiResponsesStreamHandlerCompletionLifecycle` 有 4 个用例失败。现在改为：断开分支照上游记 `client_gone`；所有 goroutine 退出后，响应已完成、结束原因是 `context.Canceled`、且没有记录错误时，调用过 `sr.Done()` 的协议记 `done`（上游原逻辑），没调用的（Claude 等）记 `eof`（内部原意）。上游用例与内部 `TestStreamScannerHandler_ClientCloseAfterCompletedIsNormalEnd` 都通过；把 eof 分支改回 `client_gone` 后内部用例失败，确认它仍守着这条行为。

### 浮动镜像 tag

`:internal-custom` 镜像表示"修改版最新版"，此前靠推同名 git tag `internal-custom` 触发构建，`release.yml` 因此也会发一个同名 Release，而且 tag 与分支同名，本地 git 命令会报 ambiguous。`7bbbaf593` 改为每次版本 tag 构建时，用该 tag 自己的两个架构镜像同时生成 `:latest` 与 `:internal-custom` 清单并签名。以后不再打或移动 `internal-custom` git tag，[部署台账 §17](patches/2026-08-15-langfuse-local-deployment.md#17-2026-11-06-打-tag-v100-rc44-internal20261106) 里的移动方法作废。本地 tag 已删除；`enterprise` 上的同名 tag 与 Release 待确认后删除。手动分支构建（`docker-image-branch.yml`）跑 `internal-custom` 分支时仍会写 `:internal-custom`，需要时注意先后顺序。另外 `/api/status` 版本号会显示具体版本 tag，不再是 `internal-custom`。

### 部署注意

1. **计费**：见上方「计费」第 1、2 条。上线前应检查 8850 上走 Anthropic 语义或声明 `prompt_excludes_cache`、且表达式没写 `cc` 的模型，决定是补 `cc` 单价还是接受按输入价收缓存写入。
2. **Redis 鉴权缓存完整性**：MAC 用 `CRYPTO_SECRET` 派生，多个节点共用 Redis 时 `CRYPTO_SECRET` 必须一致，否则缓存反复校验失败、回落数据库。升级后旧缓存全部失效一次。
3. **数据库**：GORM 组版本不变。`audit_logs`（日志库）新增联合索引 `idx_audit_time_event`，`quota_data` 新增 `cache_read_tokens`、`cache_creation_tokens` 两列，大表上建索引会有锁表时间，部署前照例先做逻辑备份。
4. **构建工具**：上游 `go.mod` 要求 Go 1.26.10；前端改用 Bun 1.4.4 的 `bun check`。本机 Bun 是 1.3.14，`bun run typecheck` 跑不起来，本次用同一套 `tsgo -b` 代替；Dockerfile 用的是上游自己的 Bun 版本。
5. **其他上游变化**：Resend 邮件服务商、通知按类型开关、渠道优先级拖拽、DeepSeek V4.1 Flash / 搜索与抓取、任务插件按厂商原生路径提供服务、普通渠道参与插件共享端点竞争、API Key 可读取所属用户额度、HTTP/2 健康检查（可选）等。

### 验证

| 命令（仓库根目录，另有注明除外） | 结果 |
| --- | --- |
| `go build ./...`、`go vet ./...` | 通过 |
| `go test ./...` | 52 个包通过；不把未配置 DSN 时跳过的集成测试计为数据库验证 |
| `cd relaykit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test ./...` | 通过（9 个包） |
| `cd tokenkit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test ./...` | 通过 |
| `go test -race ./service/langfuse/...` | 通过（324.480s） |
| `cd web && bun install --frozen-lockfile` | 通过，lockfile 不变 |
| `cd web && ./node_modules/.bin/tsgo -b`（`bun check -b` 的替代，见部署注意第 4 条） | 通过 |
| `cd web && bun run test` | 218 个文件、2615 个用例通过 |
| `cd web && bun run lint` | 未通过：151 个 error；同一 oxlint 配置下纯 rc.49 为 152 个，忽略行号比对后内部没有新增 error（少的一个仍是 `pricing-section.tsx` 嵌套三元） |
| `cd web && bun run build` | 通过，产物约 67.7 MB / gzip 20.8 MB |
| `cd web && bun run i18n:sync` | 七种语言 missingCount=0；生成的 `_reports/*.untranslated.json` 改动已还原 |

### 数据库矩阵

只使用本机新建的 `newapi-rc49-review-*` 容器和会话临时目录里的 SQLite 文件，没有连接生产库。同一份检查程序分别编译为合并前内部版 `f475dbbb8`、上游 `v1.0.0-rc.49`、合并版 `c334b1f5e` 三个二进制。每个用例先用一个版本建库并写入代表性数据，再用合并版连续启动两次（`InitDB` → `authz.Init` → `MigrateRetiredFrontendOptions` → `InitOptionMap` → 独立日志库 `InitLogDB`）。fresh 用合并版建库，internal 用合并前内部版，upstream 用 rc.49，legacy 用内部版建库后把 `idx_users_aff_code` 唯一索引换成同名 UNIQUE 约束（模拟 pgloader 遗留）。

| 引擎 | 实测版本 | fresh | internal 升级 | upstream 升级 | legacy |
| --- | --- | --- | --- | --- | --- |
| SQLite | 3.50.4（Go driver 实测） | 通过 | 通过 | 通过 | — |
| MySQL | 8.4.5 | 通过 | 通过 | 通过 | — |
| MySQL | 5.7.44 | 通过 | 通过 | 通过 | — |
| PostgreSQL | 15.17 | 通过 | 通过 | 通过 | 通过 |
| PostgreSQL | 9.6.24 | 通过 | 通过 | 通过 | 通过 |

每格检查：用户额度和中文、token 额度、渠道设置 JSON（含内部的剥离计费头、system 内联开关）、prefill JSON、decimal 价格、`quota_data` 与审计日志行、`HolidayCalendar` 等四个内部 option、分离日志库里带 `duration_ms` 的日志都保留；用户名、`aff_code`、token key、prefill name、PAT `token_hash`、审计 `event_id` 的重复插入仍被拒；合并后 `quota_data` 两个新列和 `audit_logs.idx_audit_time_event` 存在；内部建库的 `users.concurrent_ip_limit` 值与 `subscription_reset_cards` 行保留，从上游库升级时这两项被补建；两次启动后完整 schema 元数据一致，种子阶段已有的索引和约束全部还在；legacy 用例的遗留约束被删除并重建为唯一索引。MySQL 5.7.8 这一最小补丁版本仍未单独验证（同前两次记录）。验证程序和驱动脚本只放在会话临时目录，未写入仓库；四个测试容器和三个临时 worktree 已删除。

### 遗留

- rc.44 记录里的遗留项都还在：Langfuse 不追踪 Responses WebSocket；`controller.Relay` panic 时不退预扣；任务产物下载的 Bearer 回退未接 IP 限制；`controller/option.go` 两条中文硬编码提示。
- Claude 流没有接入上游的 `sr.Done()` 机制，所以「`message_stop` 已读到但还没写给客户端时断开」仍会记成 eof，与 rc.44 时的行为一样。要彻底区分，需要让 Claude 流处理在写出 `message_stop` 后调用 `sr.Done()`，可以和该修复一起提上游。

## 2026-10-13 同步上游 v1.0.0-rc.44

### 范围

- 上游 rc.36 → rc.44：219 个提交、1189 个文件；双方都改过的文件 80 个，其中 40 个冲突（后端与仓库根文件 27、前端 13），其余自动合并，靠编译、测试和重点抽查（`model/user.go`、`model/option.go`、`controller/option.go`、共享 `doRequest` 等）确认。
- 内部：合并前相对 rc.44 的 108 个非 merge 提交。`enterprise` 远端的 `internal-custom` 领先本地 4 个提交（重置卡持卡人用户名、GHCR 发布及其台账），已先快进再合并；`gitlab` 远端本机无访问权限，未抓取。

### 逐项核对

| 内部改动 | 上游是否已有等价实现 | 冲突与适配 |
| --- | --- | --- |
| Langfuse 追踪 | 无；上游只有 otel 1.41.0 间接依赖，内部 1.44.0 直接依赖覆盖 | `controller/relay.go` 并入上游新的预扣/退款 defer，顺序契约改由新测试锁定；rc.38 的 Responses WebSocket 不产生 trace（已知缺口） |
| 渠道 `cache_prompt_token_semantic` | 无 | `BuildTieredTokenParams` 同时保留内部口径参数和上游 `img_cr`、缓存读并入规则，见下方「行为变化」第 1 条 |
| 剥离 Claude 计费头 | 无；上游 rc.42 反向为 DashScope 原生 Claude 请求注入同名头，路径不相交 | 转换函数新增 `ctx` 参数；add/add 测试文件合并；开关移植到重写后的渠道抽屉 |
| Exchange Key | 无；rc.41「访问令牌」是面板 PAT，不是 relay 凭据 | `TokenAuthReadOnly` 改用上游响应形状；PAT 路由规则，`PUT /api/option/exchange-key` 仅限登录会话 |
| 每用户并发 IP 限制 | 无；rc.38「请求策略」只管亲和、重试、渠道健康 | 补挂到 Responses WebSocket（握手与每个事件）、`/v1/tasks`、插件动态任务路由、`openai_image` 任务插件链 |
| 日志毫秒耗时 | 无；`use_time` 仍为整秒 | 日志正文结构化后的签名合并；错误日志随上游挪到 `service/relay_error.go`；rc.44 CSV 导出改用毫秒 |
| 订阅重置卡 | 无；上游只有管理员按套餐重置订阅 | 后端 i18n 键改英文源文本并补七语前端翻译；使用记录改为 `common.NewMessage`；PAT 规则 |
| 用量统计缓存口径 | 无 | 接线点自动合并，测试并集 |
| GHCR 镜像发布 | 不适用 | 上游未改两个 docker workflow，自动合并后仍推 `ghcr.io/<owner>/<repo>` |
| 已归档三项 | — | 结论不变 |

各条目的冲突细节写在对应详情文档的「2026-10-13 rc.44 核对」一节。

### 行为变化与部署注意

1. **计费（只涉及表达式计费，倍率计费不变）**：`BuildTieredTokenParams` 现在完全按渠道声明的原始口径归一化。
   - 声明 `prompt_excludes_cache` 的渠道（以及 legacy Claude 派生用量）：表达式没给 `cr` 单价时，缓存读按输入价并入 `p`（此前不收费，跟随上游 `f064bffa2` 对 Anthropic 语义的同一修正）；`len` 加回缓存读写，按完整上下文选档（此前只算未缓存部分，长上下文档会被低估）；图片、音频输入仍在 prompt 里，表达式单独定价时从 `p` 扣除（此前重复计费）。
   - 声明 `prompt_includes_cache` 但上游回 Anthropic 语义用量的渠道：按含缓存口径归一化。此前表达式路径忽略这一声明，`cr` 单独定价时缓存读被重复计费；合并上游的并入规则后，`cr` 未定价时也会重复（P 从 1000 变 1800）。这一条由合并后的独立复核发现，已在 `e886f45ac` 修复，`a9fddc117` 构建的镜像含此问题，不应部署。
   - 后两类是 rc.36 起就存在的问题，按 `pkg/billingexpr/expr.md` 的自动排除与 `len` 规则一并修正；未声明口径的渠道行为不变。
2. **访问令牌（rc.41）**：面板 PAT 对未声明的路由默认拒绝，已为 12 条内部路由声明规则（Langfuse/Exchange Key 设置读 `option:read`；两者的写入仅限登录会话，因为 Exchange Key 能为任意用户派生 relay key、Langfuse 配置决定全部对话内容导出到哪里；清除活动 IP `user:write`、重置卡管理 `billing:*`、用户自助 `wallet:*`）。旧版单一面板令牌升级后 30 天内仍可用，之后被拒绝，依赖它的内部脚本需提前换新令牌。
3. **i18n（rc.43）**：面板接口消息改为英文源文本、由前端翻译。新增环境变量 `DEFAULT_LANGUAGE`（默认 `en`），决定服务端日志和未声明语言时后端消息的语言，内部部署可按需设为 `zh-CN`。重置卡使用记录从中文硬编码改为英文 key + `content_parts`，前端按查看者语言渲染；历史日志文本不变。
4. **IP 限制覆盖面扩大**：上面列出的几条任务/插件/WebSocket 链路开始计入同一滑动窗口，现网若开启了全局限制，这些调用也会受约束。
5. **数据库**：GORM 组版本未变（core 1.25.12、mysql 1.5.7、postgres 1.5.9、glebarez/sqlite 1.11.0）。上游 rc.38 的 PostgreSQL 迁移器会按 catalog 名删除与 `uniqueIndex` 字段冲突的单列 UNIQUE 约束（`ACCESS EXCLUSIVE` 锁表），随后 GORM 重建唯一索引；`users.username`、`top_ups.trade_no` 等裸 `unique` 字段不受影响。生产库来自 pgloader，已用模拟的遗留约束验证（见下方 legacy 用例），部署前仍应先做逻辑备份，并用 `SELECT conrelid::regclass, conname FROM pg_constraint WHERE contype = 'u'` 看清会被处理的约束。
6. **其他上游变化**：构建需要 Go 1.26（上游 `go.mod`、Dockerfile 已改）；rc.44 起普通用户的日志查询、导出和看板限制在最长 365 天内（日志维护可调）；游乐场数据按账号存储，升级后清空一次；任务插件运行时由 Sobek 换为 moejs。

### 验证

| 命令（仓库根目录，另有注明除外） | 结果 |
| --- | --- |
| `go build ./...`、`go vet ./...` | 通过 |
| `go test ./...` | 通过（48 个包）；不把未配置 DSN 时跳过的集成测试计为数据库验证 |
| `cd relaykit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test ./...` | 通过 |
| `cd tokenkit && GOWORK=off go build ./... && GOWORK=off go vet ./... && GOWORK=off go test ./...` | 通过（rc.39 起的新独立模块） |
| `go test -race ./service/langfuse/...` | 通过（318.191s） |
| `cd web && bun install --frozen-lockfile` | 通过，lockfile 不变 |
| `cd web && bun run typecheck` | 通过 |
| `cd web && bun run test` | 201 个文件、2359 个用例通过 |
| `cd web && bun run lint` | 未通过：163 个 error，同一 oxlint 配置下纯 rc.44 为 164 个；忽略行号比对后内部没有新增 error（少的一个是内部改过的 `pricing-section.tsx` 嵌套三元） |
| `cd web && bun run build` | 通过，产物约 67.5 MB / gzip 20.8 MB |
| `cd web && bun run i18n:sync` | 七种语言 missingCount=0 |

新增回归用例均做过反向确认：把 `PUT /api/option/exchange-key`、`PUT /api/option/langfuse` 临时放宽为 `option:write` 后 `TestSecretAndExportSettingWritesRequireDashboardSession` 失败；在 `a9fddc117` 的 `tiered_settle.go` 上，`TestBuildTieredTokenParams_PromptCacheInclusionFlag` 新增的三个用例与 `len` 断言失败（P=1200、1000、1000，len=1000）；在上游原 `export.ts` 上运行新增的 CSV 毫秒用例失败。

### 数据库矩阵

只使用本机新建的 `newapi-rc44-review-*` 容器和会话临时目录里的 SQLite 文件，没有连接生产库。每个用例先用一个版本的程序建库并写入代表性数据，再用合并后的程序连续启动两次（`InitDB` → `authz.Init` → `MigrateRetiredFrontendOptions` → `InitOptionMap` → 独立日志库 `InitLogDB`）。种子程序：fresh 为合并版，internal 为合并前的内部版 `f8775ede8`，upstream 为 `v1.0.0-rc.44`，legacy 为内部版建库后把 `idx_users_aff_code` 唯一索引换成同名的 UNIQUE 约束（模拟 pgloader 遗留）。

| 引擎 | 实测版本 | fresh | internal 升级 | upstream 升级 | legacy |
| --- | --- | --- | --- | --- | --- |
| SQLite | 3.50.4（Go driver 实测） | 通过 | 通过 | 通过 | — |
| MySQL | 8.4.5 | 通过 | 通过 | 通过 | — |
| MySQL | 5.7.44 | 通过 | 通过 | 通过 | — |
| PostgreSQL | 15.17 | 通过 | 通过 | 通过 | 通过 |
| PostgreSQL | 9.6.24 | 通过 | 通过 | 通过 | 通过 |

每格检查：用户额度和中文、token 额度、渠道设置 JSON、prefill JSON、decimal 价格、四个内部 option、分离日志库里带 `duration_ms` 的日志保留；用户名、`aff_code`、token key、prefill name、PAT `token_hash` 的重复插入仍被拒；内部的 `users.concurrent_ip_limit`、`subscription_reset_cards` 与上游的 `user_access_tokens` 在合并后同时存在，各自的种子数据保留；两次启动后的完整 schema 元数据一致，种子阶段已有的索引和约束全部还在。legacy 用例确认合并版删除了遗留约束、重建了唯一索引 `idx_users_aff_code`。

另外 `TestMigrationSchemaStability` 在 SQLite 与 MySQL 8.4.5 / PostgreSQL 15.17、MySQL 5.7.44 / PostgreSQL 9.6.24 上实际执行通过，没有被 DSN 跳过。MySQL 5.7.8 这一最小补丁版本仍未单独验证（同 rc.36 记录，只覆盖 5.7 系列的 5.7.44）。验证程序和驱动脚本只放在会话临时目录，未写入仓库，会话结束后不保留；四个测试容器已删除。

### 遗留

- Langfuse 不追踪 Responses WebSocket 会话。
- `controller.Relay` 在业务代码 panic 时不退还预扣额度：退款 defer 只看 `newAPIError`，panic 时它为 nil。上游 rc.44 与合并前的内部版本同样如此，本次未改。
- 任务产物下载 `TokenOrTaskArtifactAccessAuth` 的 Bearer 回退未接 IP 限制。
- `controller/option.go` 里两条拒绝通用接口写入 Langfuse / Exchange Key 配置的提示仍是中文硬编码，未按 rc.43 规范改成英文 key。
- `web/src/i18n/locales/_reports/*.untranslated.json` 是 `i18n:sync` 的生成物，已在 `web/.gitignore` 中，但早先被内部提交跟踪；本次没有动。

## 工作流

### 新增一个内部改动

```bash
git fetch upstream
git switch -c feat/xxx main     # 一定从 main 切，不要从 internal-custom 切
# 开发、自测
git switch internal-custom
git merge --no-ff feat/xxx -m "Merge feat/xxx into internal-custom"
```

合并后立刻做两件事：从 `patches/_template.md` 复制一份 `patches/feat-xxx.md` 填好，并在上面的表里加一行。台账更新单独一个 `docs(internal): ...` 提交即可，不要混进功能提交。

如果这个改动要提给上游，PR 正文草稿写在根目录未跟踪的 `PR_NOTICE.md` 里（`.gitignore` 之外但不提交），PR 开出来之后把链接补回台账条目。

### 同步上游

```bash
git fetch upstream tag <target-tag>
git switch main && git merge --ff-only <target-tag>
git switch internal-custom && git merge --no-ff main
```

合完之后**逐条走一遍台账**：

1. 上游是否已经收编了某条 patch（通常表现为合并时该文件冲突，且上游侧已有等价实现）。是的话把内部副本改回上游实现，条目状态改 `upstream-merged` 并移入已归档。
2. 剩下的 `internal-only` 条目，确认「与上游的冲突风险」一节里记的文件有没有被上游大改，有的话更新该节。

### 移除一条已被上游收编的 patch

先确认内部实现和上游实现语义一致：

```bash
git diff main:<file> internal-custom:<file>
```

差异清干净后，条目保留文件、改状态、填归档日期和原因，从「生效中」表移到「已归档」表。不要删除详情文档，历史部署可能还需要回查。
