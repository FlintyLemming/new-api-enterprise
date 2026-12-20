# feature/langfuse-tracing

| 项 | 值 |
| -- | -- |
| 分支 | `feature/langfuse-tracing` |
| 基线 | `origin/main` @ `58d4e9bd3` |
| 合入 commit | 线性合入（无 merge commit），tip `8eb884f4` |
| 合入日期 | 2026-08-16 |
| 状态 | `upstream-pending` |
| 上游 PR | 未提交 |

## 2026-12-20 rc.53 核对

继续保留（部分适配），上游 rc.53 仍无内置 OTLP/Langfuse 导出。

- `go.mod` / `go.sum`：采用上游 Go `1.26.12`、`brotli v1.2.7`、`klauspost/compress v1.20.2` 与 `golang.org/x/*` 依赖升级，保留直接 OTel 组（`v1.47.0` / `proto/otlp v1.11.0` / `protobuf v1.36.12`）并执行 `go mod tidy`；`go test -race -count=1 ./service/langfuse/...`（93.442s）与依赖白名单检查全部通过。
- `controller/relay.go`：合并上游 `#8550` 抽出的 `helper.StreamErrorData`（移除旧 `writeRelayStreamError`），并将 finalizer 中 `helper.StreamErrorData` 后的提前 `return` 改为 `if/else` 结构，确保流中错误或无输出失败豁免时 `langfuse.Finish` 仍必执行、不泄漏 capture 预算；同步在 `controller/relay_langfuse_test.go` 的 `TestRelayFinalizerOrdersBillingResponseAndTelemetry` 中补齐「`StreamErrorData` 在 `langfuse.Finish` 之前且 finalizer 内无早于 `langfuse.Finish` 的 `return`」AST 断言。
- `relaykit/dto/channel_settings.go` 及前端 `channels/{drawers/channel-mutate-drawer.tsx,lib/channel-form.ts,types.ts}` 与上游 `no_charge_empty_failure` 取并集；`service/tiered_settle.go`、`service/text_quota.go` 无上游变动，`cache_prompt_token_semantic` 逻辑不变。

## 2026-11-28 rc.52 核对

继续保留，上游 rc.50–rc.52 仍无内置 OTLP/Langfuse 导出。

- 上游 `#8271`（`7b857f5a1`）新增了通用请求处理插件 `report` 钩子（`relay/requestplugin/report.go:118-277`），支持将最多 1 MiB 响应体与用量/费用传给 JS 插件，但不提供内置 Langfuse/OTLP exporter、配置 UI、按 attempt 拆分的 generation 层次或 `cache_prompt_token_semantic` 计费语义。
- 上游 `#8271` 新增的提供商插件通道 `relay/channel/providerplugin/chain.go:168` 通过共享 `channel.DoRequest` 发包，自动覆盖 `langfuse.BeginAttempt`。
- `controller/relay.go`：合并上游 `requestplugin.Report`、`requestplugin.Ingress` 与 `requestplugin.Reply`；`defer requestplugin.Report` 置于最外层（LIFO 最晚执行，在 `pacer.Close()` 与 `langfuse.Finish` 之后），`finishReply()` 在 `langfuse.EndAttempt` 之前调用以确保缓冲输出进入 `CaptureWriter`；`controller/relay_langfuse_test.go` 全部通过。
- `go.mod` / `go.sum`：上游 `#8326`（`6627f0e3f`）将间接依赖 `go.opentelemetry.io/otel` 与 `otel/trace` 升至 `v1.47.0`，内部直接依赖 OTel 组件一并对齐至 `v1.47.0` 并执行 `go mod tidy`；`go test -race ./service/langfuse/...`（90.803s）与导入白名单检查全部通过。
- `web/src/features/system-settings/integrations/__tests__/langfuse-settings-section.test.tsx`：上游 `#6999` 移除 `happy-dom` 依赖改用 `jsdom`，测试适配为直接使用 Vitest `jsdom` 全局环境，5 个用例通过。
- `service/tiered_settle.go`、`service/text_quota.go` 上游无变动，`cache_prompt_token_semantic` 逻辑不变。

## 2026-11-09 rc.49 核对

继续保留，rc.45–rc.49 仍无 OTLP/Langfuse 导出。

- `relay/channel/api_request.go`：`langfuse.BeginAttempt` 保留在共享出站边界，放在上游新加的 `ContextKeyUpstreamRequestOrigin` 写入之后、`relayClient.Do` 之前。
- `service/tiered_settle.go`：`cache_prompt_token_semantic` 的口径参数与上游 12h 缓存写入定价、Claude 缓存写入拆分归一化同时保留；声明 `prompt_excludes_cache` 的非 Claude 渠道现在与 Claude 语义一致，未定价的缓存写入也并入 `p`。这是计费行为变化，见[总台账 rc.49 节](../README.md#2026-11-09-同步上游-v100-rc49)。
- `go.mod`：OTel 仍为内部直接依赖 1.44.0。

## 2026-10-13 rc.44 核对

继续保留：rc.37–rc.44 仍无 OTLP/Langfuse 导出，`go.mod` 里上游只有间接依赖 `go.opentelemetry.io/otel` 1.41.0，被内部直接依赖的 1.44.0 覆盖。

- `controller/relay.go`：上游把预扣费抽成 `relay.PrepareRequestBilling`，失败退款与违规扣费改为预扣成功后注册的 `relay.RefundFailedRequestBilling` defer，另加 perf-metrics defer 和请求策略终止记录，渠道错误处理移到 `service/relay_error.go`。内部 finalizer 并入上游写响应的 defer：`langfuse.Begin` 仍紧跟 `GenRelayInfo`、早于 `PrepareRequestBilling`（敏感词和额度拒绝照样有 trace）；退款 defer 注册在 finalizer 之后，按 LIFO 先于写响应和 `langfuse.Finish` 执行；panic 由 finalizer 收尾后重新抛出。`billingPhaseReached` 由「预扣成功后才注册退款 defer」取代。`controller/relay_langfuse_test.go` 改为断言新结构（新增 `TestRelayRefundsOnlyAfterBillingWasReserved`）。
- `service/text_quota.go` / `service/quota.go`：结算点 Recorder 快照保持原位，日志改用上游 `common.LogText`；音频结算改用上游 `PostAudioConsumeQuota(..., nil)` 新签名，`settlesAsAudioUsage` / `responsesSettlesAsAudio` 保留，Responses 结算走上游新抽出的 `ConsumeResponsesQuota`。
- `service/tiered_settle.go`：内部 `promptTokensIncludeCache` 参数与上游 `img_cr`、Anthropic 语义下「`cr` 无单价时并入 P」同时保留。合并后复核发现声明 `prompt_includes_cache` 的 Anthropic 语义用量会重复计入缓存读，`e886f45ac` 改为完全按声明的原始口径归一化，并修正排除缓存口径的 `len` 与图片/音频扣除（详见 [总台账 rc.44 节](../README.md#2026-10-13-同步上游-v100-rc44)）。
- PAT 路由规则：`GET /api/option/langfuse` 需 `option:read`；`PUT /api/option/langfuse` 仅限登录会话，因为它决定全部对话内容导出到哪个 Host。
- 已知缺口：rc.38 新增的 Responses WebSocket 会话（`relay/responses_websocket.go`）不经过 `controller.Relay`，不产生 trace；`langfuse.BeginAttempt` 在无 Recorder 时为 no-op，不影响计费。
- 验证：`go test ./...`、`go test -race ./service/langfuse/...`（318.191s）通过。

## 2026-09-09 rc.36 核对

继续保留，上游未提供等价 Langfuse OTLP 配置、导出和 session/usage 归属。转换 sidecar、hosted tools 与 usage 合并修复采用上游实现；内部 `cache_prompt_token_semantic`、summary 的折叠标志及结算点 Recorder 快照继续保留。

`service/text_quota.go` 冲突保留渠道声明分支，同时采用上游 `max` 写法；新增内置价格测试适配四参数 `BuildTieredTokenParams`（OpenAI prompt 为 inclusive）。OTel 依赖组保持 1.44.0，以满足现有 `WithHTTPClient` 用法。retry/finalizer 顺序与唯一 `BeginAttempt` 入口回归通过。新的计费模型标识和日志权限投影不回退。验证见 [同步记录](../sync-rc36-2026-09-09.md)。

## 为什么要这个改动

New API 自身只留结构化消费日志，没有可回看的对话级追踪：一次请求用了哪个渠道、重试了几次、每次尝试的
真实上游模型与耗时、客户端实际收到的正文，出问题时只能靠日志拼。这条 patch 增加**可选**的 Langfuse OTLP
导出：默认关闭，开启后每个受支持的共享 HTTP 对话请求产生一个 trace（root + 每次上游尝试一条 generation），
带 user/session、模型参数、互斥 usage 桶、New API 权威 cost，以及限长脱敏后的 input/output。

不开启时除了少量 nil 检查之外没有任何行为变化；开启后 telemetry 的任何故障（Langfuse 宕机、凭证失效、
队列饱和、内容处理 panic）都不允许改变 relay 的状态码或响应正文。

设计文档：`docs/superpowers/designs/2026-08-12-langfuse-conversation-tracing-design.md`。

## 改动内容

按模块列出行为变化：

- `setting/langfuse_setting/` — 新增配置组 `langfuse_setting`：字段上下界、Host 规范化（scheme/authority/base path）
  与 OTLP traces URL 拼接、整组原子校验（含单 span 正文包络与队列内存规划上限）、不可变 `Snapshot`。
- `service/langfuseconfig/` — 控制面：整组持久化、周期 reconcile、向数据面发布快照。只有它依赖 `model`。
- `service/langfuse/` — 数据面：runtime/exporter（OTLP HTTP + gzip + Basic auth、403 不重试的专用 transport、
  计数装饰器、限频错误处理、退休安全的 lease）、确定性采样与 trace ID 派生、session 身份提取、
  有界捕获 writer、脱敏与合法 JSON 截断、四协议 output 聚合、Recorder 生命周期与异步 materialization。
  该包的项目内直接依赖被 AST/import 测试限制在白名单内。
- `controller/` — 专用 `GET/PUT /api/option/langfuse`；通用 option 端点拒绝一切 `langfuse_setting.*`；
  relay retry loop 统一 finalizer：`Begin` → 每轮 `EndAttempt` → 计费阶段 → `Finish`。
- `relay/` — 共享 `doRequest` 在 `relayClient.Do` 前唯一一次 `BeginAttempt`；`relay/constant` 新增纯函数
  Gemini action/model 分类器（embedding/predict/imagen 不产生 trace）。
- `service/` — `PostTextConsumeQuota` / `PostAudioConsumeQuota` 在结算点把最终 usage/quota 快照给 Recorder。
- `relaykit/`、`relay/common`、`model/` — 计费前置：渠道设置 `cache_prompt_token_semantic`、
  `BuildTieredTokenParams` 改为接收原始 prompt cache 归属标志、summary 增加 fold 感知标志。
- `web/src/features/system-settings/integrations/` — Langfuse 设置区块：与后端一致的校验、首次/重新启用必须
  显式选择 Sample Rate 与 Send Content、容量提示、secret 保留/替换/清除；七语言文案。

## 部署影响

**新增 option key（全部 `langfuse_setting.` 前缀，通用 option 接口读写不到）**：
`enabled`、`host`、`public_key`、`secret_key`、`environment`、`sample_rate`、`send_content`、
`max_content_bytes`、`max_response_bytes`、`max_in_flight_capture_bytes`、`max_session_body_bytes`、
`session_header_names`、`session_body_paths`、`queue_size`、`batch_size`、`flush_interval_seconds`。
无数据库迁移；不配置即保持关闭。

**内存规划（出厂默认值）**：单请求捕获预留 `2*max_content_bytes + max_response_bytes` = 640 KiB，
全局预算 512 MiB ⇒ 约 819 个并发正文捕获槽位。正文常驻基线按
`max_in_flight_capture_bytes + (queue_size + 3*batch_size) * max_queued_span_bytes` 规划，默认约 582 MiB，
另需为 relay 业务流量与 Go runtime 单独留量。调低采样率不是唯一容量旋钮，长流式场景应同时调低内容上限。

**ingress body limit 必须由部署者按实测值配置**。实测（真实 exporter 出网字节，见
`service/langfuse/otlp_envelope_test.go` 与 `docs/internal/e2e/2026-08-15-langfuse-e2e-report.md` 第 4 节）：

| 配置 | 单次 OTLP 请求 protobuf | gzip（不可压缩正文） | 最坏投影 `batch*(2*content+response)` |
| -- | -- | -- | -- |
| 出厂默认（content 64KiB / response 512KiB / batch 16） | 2,112,371 | 1,592,265 | 10,485,760 |
| content 1MiB / response 64KiB / batch 1 | 2,098,180 | 1,580,439 | 2,162,688 |
| content 4KiB / response 8MiB / batch 1 | 9,209 | 3,997 | 8,396,800 |

按最坏投影配置解压后 body 上限即可；Langfuse 自身的 9,500,000 单 span warning 与 16 MiB 请求 warning 都只
记录不拒绝，不能当作 ingress 依据。

**启用步骤**：`PUT /api/option/langfuse` 或管理界面填写 Host/Public Key/Secret Key，并显式选择 Sample Rate
与 Send Content（缺任一不保存）。Secret Key 永远不会被任何接口返回。

**完整部署说明**见 `docs/langfuse.md`（面向部署者，含 compose 增量、共用 pg/clickhouse/redis 的实测结论、
容量规划与 ingress 配置）。其中一条硬约束：Langfuse 4.6 的 ClickHouse 迁移需要 25.x，new-api compose 注释
里建议的 24.8 会在 `0039_create_events_full` 失败（`code: 80, Only literals can be skip index arguments`）。

## 与上游的冲突风险

- `controller/relay.go` 的 retry loop 与统一 finalizer 是上游活跃文件。同步上游时保留内部的
  `Begin`/`EndAttempt`/`Finish` 调用点，并重新确认计费阶段顺序仍是
  `NormalizeViolationFeeError → Refund → ChargeViolationFeeIfNeeded → 写响应 → Finish`。
- `relay/channel/*/` 的共享 `doRequest`：`BeginAttempt` 必须保持「`relayClient.Do` 前唯一一次」，
  上游若拆分该函数需要重新定位调用点，由 `TestAttemptHookHasExactlyOneCallSite` 兜底。
- `service/text_quota.go` / 音频结算路径：上游改 usage 组装时要重新确认结算点快照仍在同一位置。
- `relaykit/dto/channel_settings.go` 与前端渠道抽屉、七个 locale 文件属于机械冲突，取并集即可（rc.30 起该结构多了上游的 `task_plugin_key` 字段）。
- `go.mod` 的 OpenTelemetry 依赖组（v1.44.0）已转 direct，上游若引入自己的 OTel 版本需要统一。
- 2026-09-01 同步 rc.30 实况：上游把 web 测试运行器换成 vitest，本条目的四个前端测试文件已从 `node:test` 转为 vitest 导入。

## 验证方式

```bash
go test ./service/langfuse/... ./service/langfuseconfig/... ./setting/langfuse_setting/... ./relay/constant/...
```

```bash
go test -race ./service/langfuse/...
```

```bash
go list -deps ./service/langfuse | grep -E '^github.com/QuantumNous/new-api/(service|model|controller|relay/channel)' | grep -vx 'github.com/QuantumNous/new-api/service/langfuse'
```

```bash
go test ./... && go build ./...
```

```bash
cd relaykit && GOWORK=off go build ./... && GOWORK=off go test ./...
```

```bash
cd web && bun run typecheck && bun run build && bun test src/features/system-settings/integrations/__tests__/
```

手工验证：对真实 Langfuse 的端到端验收见
`docs/internal/e2e/2026-08-15-langfuse-e2e-report.md`（13/13 用例组通过，含 trace name fallback、usage 入库
口径、推价抑制、多 attempt/denylist、根路径与 base path 两种部署）。

这条特性另有一套**部署侧**的记录，是在 8850 生产环境上线并跑真实流量得来的，与上面的代码级验收互补：
`docs/internal/patches/2026-08-15-langfuse-local-deployment.md`（容量规划、回滚路径、压测、上线后全量对账）
与 `docs/internal/e2e/2026-08-15-langfuse-8850-traffic-acceptance.md`（真实流量验收）。两者跑的 Langfuse
版本不同（4.2.0 对 4.6.0），出现结论差异时以各自记录的环境为准。

注意两条与计划书不一致但已确认的执行细节：

- `plan-8` 里的 `go test ./service/langfuse -run TestPackageBoundaries` 匹配不到任何用例，实际测试名为
  `TestDataPlaneDirectImportsStayInsideWhitelist` 等五个（见 `package_boundaries_test.go`）。
- `plan-8` 里的 `go list -deps | grep -E 'new-api/(service|…)'` 会把被测包 `service/langfuse` 自己算作违规，
  必须像上面那样排除自身。

`go test ./...` 依赖 `web/dist` 存在（根包 `embed`），需要先跑一次前端构建。

## 退出条件

上游合并等价的 Langfuse/OTLP 导出能力后，确认其配置键名、采样与 session 作用域语义、usage/cost 归属规则与
本实现一致，改用上游实现并归档本条。若上游明确拒绝该功能，状态改为 `internal-only` 长期保留。
