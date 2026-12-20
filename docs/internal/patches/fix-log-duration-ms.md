# fix/log-duration-ms

| 项 | 值 |
| -- | -- |
| 分支 | `fix/log-duration-ms` |
| 基线 | `internal-custom` @ `7ddc7866` |
| 合入 commit | `0da33748`（merge；内容早前已以 `d535b112` cherry-pick 进入，merge 只补血统） |
| 合入日期 | 2026-09-01 |
| 状态 | `upstream-pending` |
| 上游 PR | 未提交 |
| 扩展 | 2026-12-03 `fix/sync-task-log-timing`：提交时即完成的任务记录用时与首字，合并提交 `aa7a2bda9`，见下节 |

## 2026-12-20 rc.53 核对

继续保留（含 2026-12-03 `fix/sync-task-log-timing` 扩展）：上游 rc.53 日志仍用整秒、任务提交仍记 0。

- `relay/relay_task_test.go`：取 import 并集（`"testing/iotest"` + `"time"`），在 `TestRelayTaskSubmitAcceptsAnySuccessfulUpstreamStatus` 同时保留上游 `assert.Nil(t, taskErr.Upstream)` 与本地 `info.StartTime` / `HasSendResponse()` 断言。
- `web/src/features/usage-logs/components/__tests__/mobile-card.test.tsx`：保留文末双方测试用例（本地毫秒耗时/吞吐 `it.each` 与上游 `labels a no-output upstream failure apart from other errors`）。
- `relay/relay_task.go`、`service/relay_error.go`、`service/task_billing.go`、`controller/channel-test.go`、`model/log.go` 及前端 `usage-logs/*` 自动合并无冲突；七语 locale 保留上游 `#8571` 对 `ru`/`vi` `Timing` 的修订；`README.md` 同步补齐 `fix/sync-task-log-timing` 说明。

## 2026-12-03 扩展：提交时即完成的任务记录用时与首字

分支 `fix/sync-task-log-timing` 从 `internal-custom` @ `68162d3d4` 切出（依赖本 patch 的 `UseTimeMillis`，`main` 上没有，所以没有按惯例从 `main` 切），功能提交 `b440e4ed7`，以 `--no-ff` 合入，合并提交 `aa7a2bda9`。

**为什么**：本 patch 当初让 task 计费路径传 0（未知），不写 `duration_ms`。这对异步任务成立，提交时任务还没跑完；但提交响应里就带回结果的任务也被一起跳过了。市场插件 TypeSafe 1.2.0（`jev-*` 模型，`POST /v1/systemone`）就是这样：日志 `use_time` 为 0，没有 `duration_ms` 和 `frt`，日志页只显示"用时 0.0s"，看不到首字。

**改动**：

- `relay/relay_task.go` — `RelayTaskSubmit` 在上游返回 2xx 时把 `FirstResponseTime` 设为当前时间。重试复用同一个 `RelayInfo`，所以直接赋值，以最后成功的那次为准，不用只记一次的 `SetFirstResponseTime`。
- `service/task_billing.go` — `LogTaskConsumption` 只在任务提交时已是 `SUCCESS` / `FAILURE` 时传 `UseTimeMillis`（得到 `use_time` 与 `other.duration_ms`），并写 `other.frt`（上游响应到达减请求开始，毫秒）。异步任务，以及 OpenAI 图片同步协议（日志写完后还要等上游任务）仍不记时间。只加日志字段，额度、预扣和结算不变。
- 前端 `timing-metrics-cell.tsx` 新增 `isSyncTask`：`task_sync` 且带 `frt` 的日志也显示"首字"；没有 `frt` 的旧同步任务日志不显示，避免出现"首字 N/A"。`common-logs-columns.tsx`、`common-log-mobile-card.tsx` 传入该属性，`details-dialog.tsx` 的 FRT 同样对同步任务放开。
- 测试：`relay/relay_task_test.go`（2xx 记录、非 2xx 不记录）；`service/task_billing_test.go` 已有表测加 `wantTiming` 列，覆盖异步、即时成功、OpenAI 图片等待、即时失败四种；新增 `web/.../components/__tests__/timing-cell.test.tsx`（桌面表格时间列），`mobile-card.test.tsx`、`detail-preview.test.tsx` 各加一例。都先在旧实现下失败，改后通过。

**语义**：非流式请求严格说没有首字。这里的首字是上游响应到达网关的时刻，此时答案已经算完；用时在此基础上再加插件解析、写任务、结算和写日志。用真实 TypeSafe 1.2.0 插件走控制器全链路（模拟上游延迟 300ms）实测：`frt` 302、`duration_ms` 310、`task_sync` true。顺带影响：请求插件 `report` 记录里任务提交的 `firstResponseMs` 由空变为上游响应时间。

**验证**：`go build ./...`、`go vet ./service/ ./relay/`、`go test ./...`（55 个包）通过；`web/` 的 `bun run test`（254 个文件 / 3058 个用例）、`tsgo -b`、改动文件 `oxlint` 通过。本机 bun 1.3.14 没有 `bun check`（CI 用 1.4.4），类型检查直接跑 `tsgo -b`。`format:check` 报的 14 个文件和 `copyright:check` 报的 27 个文件都是既有问题，不含本次新增的行。没有表结构变化。

**冲突风险**：`service/task_billing.go` 的 `LogTaskConsumption` 与 `relay/relay_task.go` 的提交流程上游常改，合并时确认计时仍在上游 2xx 之后、`RecordConsumeLog` 之前。`TestLogTaskConsumptionMarksInlineResultsAndDiscardedArtifacts` 是上游测试，本扩展给表加了第 7 列，上游改它的表行时要补列。前端 `timing-metrics-cell.tsx` 的 `showFirstToken` 及三个调用点按行整合。

## 2026-11-28 rc.52 核对

继续保留：上游 `model/log.go`（`UseTimeSeconds`）与 `service/relay_error.go` 仍为整秒；上游 `#8271` 新增的 `duration_ms` 仅属于请求插件步骤（`RequestPluginStep`）与插件 `report` 记录，不写入消费/错误日志表；`bb30732b8` 仅统一缓存 TTL 标签，未改请求耗时。

- `service/relay_error.go`：上游 `#8271` 将错误日志记录抽为 `RecordRelayErrorLog(c, channelId, err, relayInfo)` 供渠道错误和请求插件拦截共用，同步改为计算 `time.Since(startTime).Milliseconds()` 并传入 `model.RecordErrorLog`。
- `model/log.go`：自动合并上游 `#8271` 新增的 `ContextKeyConsumeLog` 写入，确认 `relay/requestplugin/report.go` 通过 `ContextKeyRequestStartTime` 自行计算耗时，不读取 `UseTimeSeconds`。
- 前端 `common-logs-columns.tsx`、`details-dialog.tsx`、`format.ts` 自动合并，毫秒耗时与旧日志回退逻辑保持不变。

## 2026-10-13 rc.44 核对

继续保留：上游日志 `use_time` 仍是整秒；rc.39 起上游另有聚合性能指标（`perf_metrics.total_latency_ms`），不写日志行。

- `model/log.go`：上游把日志正文改为结构化 `Content []*common.Message` 并经 `other.setContent` 写 `content_parts`；`RecordConsumeLogParams` 合并为 `Content []*common.Message` + `UseTimeMillis`，`duration_ms` 在 `setContent` 前写入。
- 上游把渠道错误日志挪到 `service/relay_error.go` 的 `ProcessChannelError`，毫秒计时随之移植；`controller/channel-test.go`、`service/violation_fee.go` 按新签名合并。
- 前端：`common-logs-columns.tsx` 以上游版本为底重放 TPS 与 Timing 两处毫秒逻辑；移动卡片只合并 import。rc.44 新增的日志 CSV 导出原先写 `use_time` 秒数，改为同样优先 `duration_ms`（如 `1.543s`），`export.test.ts` 新增用例，上游原实现下该用例失败。

## 2026-09-09 rc.36 核对

继续保留，上游 `use_time` 仍为秒且未提供毫秒字段。适配 `*model.LogOther`：通过 `SetPublic("duration_ms", ...)` 添加耗时，保留上游对 admin/root/audit 元数据的隔离；`RecordErrorLog` 使用上游 `channelError.ChannelId` 来源。

上游将普通移动端卡片抽到 `common-log-mobile-card.tsx`，在新组件接入毫秒耗时和 TPS；旧 `usage-logs-mobile-card.tsx` 已与上游一致，不保留已删除的布局。新增组件测试覆盖 500ms 短请求显示 0.5s / 200 t/s，以及旧秒数日志回退。上游原组件该测试失败，适配后通过。后续冲突应逐行为整合，不能整文件覆盖上游。验证见 [同步记录](../sync-rc36-2026-09-09.md)。

## 为什么要这个改动

日志的 `use_time` 列只存截断后的整秒（历史契约，保留兼容），而首 token 时间（`other.frt`）已是毫秒。总耗时被显示精度卡在秒级，短请求（几百毫秒）在日志 UI 里要么显示 0 要么无从分辨。这条 patch 让总耗时也以毫秒落库并显示。

## 改动内容

- `model/log.go` — `RecordConsumeLog` / `RecordErrorLog` 的 `UseTimeSeconds` 参数改为 `UseTimeMillis`；毫秒值写入 `other.duration_ms`，`use_time` 列仍由 ms/1000 派生（整秒契约不变）；0 表示未知（异步 task/MJ 计费路径），不写 `duration_ms` 键。提交时即完成的任务自 2026-12-03 起也记录，见上文扩展
- `controller/relay.go`、`controller/channel-test.go`、`service/quota.go`、`service/text_quota.go`、`service/violation_fee.go` — 各调用点改用 `UnixMilli` 计时，顺带消除了 `Unix()` 秒截断带来的最多 1 秒偏差
- `web/src/features/usage-logs/` — 新增 `resolveDurationSeconds`：优先读 `other.duration_ms`，旧日志回退 `use_time`；接入 timing 单元格、移动端卡片、详情弹窗和 tokens/秒 计算
- `model/log_duration_test.go`、`web/.../lib/__tests__/duration.test.ts` — 钉住 consume/error 日志的 `duration_ms` 契约与前端回退行为

## 部署影响

无数据库迁移（`other` 是 JSON 文本列，新增键不改 schema）。旧日志没有 `duration_ms`，前端自动回退到 `use_time` 显示。

## 与上游的冲突风险

`model/log.go` 的 `RecordConsumeLog` 签名变了，上游若在其它路径新增调用点，合并时会编译失败——这是好事，直接按新签名传毫秒即可。`service/quota.go` 计费结算区上游常改，确认计时起点没被上游重构挪走。前端 usage-logs 目录随上游布局更新，仅移植毫秒耗时与兼容回退行为。

2026-09-01 同步 rc.30 实况：上游重构了移动端日志卡片（`usage-logs-mobile-card.tsx` 抽出 `task-mobile-layout`），合并取 import 并集即可，`resolveDurationSeconds` 回退逻辑位置不变；`duration.test.ts` 已随上游测试运行器切换从 `node:test` 转为 vitest 导入。

## 验证方式

```bash
go test ./model -run Duration
go test ./service -run TestLogTaskConsumption
go test ./relay -run TestRelayTaskSubmitAcceptsAnySuccessfulUpstreamStatus
cd web && bun run typecheck && bun run test -- duration timing-cell mobile-card detail-preview
```

手工验证：发一次短请求，日志详情里总耗时显示毫秒级数值（如 0.42s），`other.duration_ms` 有值而 `use_time` 为 0。发一次同步任务请求（如 TypeSafe `jev-*`），日志时间列同时显示首字与用时，`other.frt` 与 `other.duration_ms` 都有值。

## 退出条件

上游把 `use_time` 改成毫秒或提供等价字段后，删掉内部实现与前端回退逻辑，条目移入已归档。
