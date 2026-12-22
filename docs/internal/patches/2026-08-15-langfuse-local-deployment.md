# 8850 部署切换到 fork 构建并启用 Langfuse

日期：2026-08-15（2026-08-16 追加 §9：生产对账与流式截断修复）
执行计划：`docs/superpowers/plans/2026-08-15-langfuse-local-deployment.md`
设计文档：`docs/superpowers/designs/2026-08-15-langfuse-local-deployment-design.md`
验收报告：`docs/internal/e2e/2026-08-15-langfuse-8850-traffic-acceptance.md`

> **这份台账记的是"这套部署怎么上的线"，不是内部 patch 条目。** 特性本身的 patch 台账在
> `docs/internal/patches/feature-langfuse-tracing.md`，那份按 `README.md` 的
> `patches/<分支名>.md` 约定命名并登记在总表里；本文按日期命名，是同一个特性的部署与运维记录，
> 没有进总表。两份内容互补，读的时候一起看：那份讲代码改了什么、要不要提上游，本文讲
> 8850 这套环境实际怎么配、容量怎么算、出过什么问题、怎么回滚。

## 1. 变更内容

- `/home/flintylemming/appdata/8850-new-api` 的 `new-api` 容器从上游镜像 `calciumion/new-api:latest`（revision `0ab02020`，2026-08-01 构建）切换到本机构建的 fork 镜像。首次上线为 `new-api:langfuse-750452c0`（image `9c8570cf79f0`，217 MB，代码 revision `750452c0`，领先上游 73 个 commit）；当晚因审计需求抬高正文上限后重建为 `new-api:langfuse-02dc4189`（image `07d309327292`，217 MB）；次日修复流式响应缓冲区后重建为 `new-api:langfuse-0b05ce5c`（image `fd872dd9091a`）；当天并入远端分支后再次重建为 **`new-api:langfuse-b8120389`**（image `6f52df4326b4`），这是当前运行的镜像，详见 §9。
- 新建专用 Langfuse 实例 `/home/flintylemming/appdata/8858-langfuse-newapi`（Langfuse 4.2.0，六服务，仅发布 `8858->3000`），org `newapi` / project `new-api-8850`。既有的 `18081-langfuse`（服务 agentgateway 项目）未做任何改动。
- `8850-new-api/compose.yaml` 改动两处：`image` + `pull_policy: never`；`new-api` 服务显式声明 `networks: [default, langfuse]`，顶层新增 external 网络 `8858-langfuse-newapi_default`。
- Langfuse 集成经 root 专用接口 `PUT /api/option/langfuse` 启用：`host=http://langfuse-web:3000`、`environment=production`、`send_content=true`。
- **采样率最终为 `1.0`（全采集）**：本部署是企业内部环境，有审计要求"不得遗漏任何请求的内容"。计划原本的两段式（验收后降到 `0.1`）曾短暂执行，随后按审计口径改回 `1.0`。
- **正文上限由 1 MiB 抬到 4 MiB**（commit `02dc4189`）：改的是 `setting/langfuse_setting/config.go` 的 `maxContentBytes`（1 MiB→4 MiB）与 `queueBodyPlanningLimit`（256 MiB→2 GiB），并同步前端镜像校验、UI 输入框 `max` 属性与 7 个语种的校验文案。镜像重建为 `new-api:langfuse-02dc4189`。运行时容量参数：content=4 MiB、response=512 KiB、queue=128、batch=4、in_flight=8 GiB。

## 2. 部署影响

- **新增 option keys**：`langfuse_setting.*`（含 secret，`GET /api/option/langfuse` 只回 `secret_key_configured` 布尔值，通用 options 接口拒绝这些 key）。
- **schema**：`AutoMigrate` 给 `midjourneys` 加了 `token_id`、`billing_channel_id` 两列（bigint，默认 0）。无新表，`logs`（ClickHouse）结构未变。
- **启动顺序耦合**：`8850-new-api` 现在依赖 external 网络 `8858-langfuse-newapi_default`，Langfuse 栈必须先于 new-api 启动。
- **版本号展示**：`/api/status` 的 `version` 由 `v1.0.0-rc.23` 变为空字符串——仓库 `VERSION` 文件为空（上游行为），fork 构建未注入 ldflags。版本识别以镜像 tag 为准。
- **`docker compose up` 必须带 `--no-deps`**：本次 `up -d new-api` 连带重建了 postgres 与 clickhouse。根因是这两个容器相对当前 compose 存在既有 config-hash 漂移（用切换前的 compose 做 dry-run 同样判定需要重建），非本次编辑引入；数据走 bind mount 未受影响，约 10 秒恢复 healthy。漂移现已消除。

## 3. 容量规划

**审计档（2026-08-16 起生效）**：`max_content_bytes=4 MiB`、`max_response_bytes=64 MiB`、`max_in_flight_capture_bytes=32 GiB`、`queue_size=128`、`batch_size=4`、`sample_rate=1.0`。（08-15 的初版是 response=512 KiB、in_flight=8 GiB，为什么改见 §9。）

**两个预算是不同的量，不要再合并**：

- **单 span 正文 = `2×content`**，因为一个 span 只带一份 input 加一份 output，两者都已被 `prepareContent` 压到 `max_content_bytes`。
- **单次捕获预留 = `2×content + response`**，是这个请求占住的内存。`response` 缓冲的是带帧的原始 SSE，worker 聚合成 output 后就丢弃，**从来不进 span**。

| 项 | 表达式 | 值 | 约束上限 |
| --- | --- | --- | --- |
| 单 span 正文 | `2×content` | 8,388,608 B（8.00 MiB） | 9,000,000（`LANGFUSE_OTEL_MAX_SPAN_BYTES` 默认值下的余量） |
| 单次捕获预留 | `2×content+response` | 75,497,472 B（72 MiB） | 仅受 `in_flight` 约束 |
| 并发捕获槽 | `in_flight/预留` | 455 | 峰值并发实测约 34（p90 口径约 72） |
| 正文规划 | `(queue+3×batch)×span正文` | 1.09 GiB | 2 GiB（`queueBodyPlanningLimit`） |

预算耗尽时该请求降级为 metadata-only（`ReserveCapture` 返回 nil），不重试、不影响 relay；455 个槽对 p90 并发有 6 倍余量，正常不会触发。最坏实际内存 `455×72 MiB ≈ 32 GB`，宿主机 2 TB。

**为什么 `queueBodyPlanningLimit` 只到 2 GiB**：理论最大规划量 `(256+3×32)×(2×4 MiB) = 2.75 GiB`。设成 2.75 GiB 以上这条校验就永远触发不了，变成死规则；2 GiB 既放行审计档配置，又保留实际约束力。

**单 span 包络为什么没有运行时检查**：`max_content_bytes` 的字段上限（4 MiB）本身就保证了 `2×content ≤ 9,000,000`，等 `Validate` 跑到包络那一步，该条件已恒成立，写成运行时检查就是死代码。改为编译期声明 `const _ = uint(maxQueuedSpanBytesLimit - 2*maxContentBytes)`——将来谁抬 `maxContentBytes` 会直接编译失败。

**字节/token 实测**：4.49 B/token（Phase A 四档实测，见 §7）。因此 4 MiB ≈ 93 万 token，覆盖 7 天真实流量的最大值 71.7 万 token；上游模型 `deepseek-v4-flash-0731` 的 1M 上下文硬限会先于捕获上限拒绝请求。

## 4. 回滚

三级，按影响面从小到大：

1. **关开关**：`PUT /api/option/langfuse` 置 `enabled=false`（`secret_key` 传空字符串即保留已存密钥）。exporter 停止，其余功能不受影响。
2. **回上一版 fork 镜像**（只撤 §9 的流式缓冲区改动）：`compose.yaml` 改回 `image: new-api:langfuse-02dc4189`（`07d309327292`，仍在本地），`docker compose up -d --no-deps new-api`，再把两个 option 回写成 `max_response_bytes=524288`、`max_in_flight_capture_bytes=8589934592`（旧值存于 `backups/langfuse-pre-streambuffer-20260816T113133Z.txt`）。**顺序不能反**：旧镜像的校验器会拒绝 64 MiB 的 `max_response_bytes`。中间版本 `new-api:langfuse-0b05ce5c`（`fd872dd9091a`）也还在本地，但它缺远端的 attempt 分类修复，除非专门要隔离 §9.6 的合并，否则不要回到它。
3. **回上游镜像**：`compose.yaml` 改回 `image: calciumion/new-api:latest`，去掉 `pull_policy` 与两处 `networks`，`docker compose up -d --no-deps new-api`。`midjourneys` 的两个多余列被上游忽略，**不需要恢复数据库**。
   - 上游镜像锚点：`backups/rollback-anchor-20260815T144457Z.txt`，`calciumion/new-api@sha256:bacbbfbed64b4579213316e0ed78415985223bb20c47fbc24572dd7be5aa1695`；已额外打保险 tag `calciumion/new-api:pre-langfuse-20260815`，防止将来 `pull latest` 后旧镜像变 dangling 被 prune。
4. **恢复库**：`backups/newapi-pre-langfuse-20260815T144457Z.dump`（331 MiB，custom 格式；已用 `pg_restore -l` 与全量 `-f /dev/null` 解压校验，逐表对账 `users` 354 / `tokens` 475 / `channels` 6 / `options` 37 / `logs` 7,633,444 与线上一致）。仅在数据异常时使用。

Langfuse 新栈可独立 `docker compose down` 而不影响 new-api：实测停机 50 秒期间 8/8 relay 请求正常、延迟与基线重叠、扣费三方吻合，导出错误只有一行聚合日志；窗口内 7 个请求有 4 个 trace 恢复后补投成功、3 个 trace（6 span）按设计丢弃。

## 5. 已知限制

- **minio 未发布宿主机端口**，媒体预签名地址保持内网 `http://minio:9000`，Langfuse UI 的媒体预览不可用（本集成上报文本 JSON 正文，不受影响）。
- **Langfuse 跑在 v4 `events_only` 模式**，v3 的 `GET /api/public/traces` 已停用，只能用 `GET /api/public/v2/observations?fromStartTime=&toStartTime=`。且该接口的 `traceName` 字段对本项目恒为空串（trace 名由 root span name 回退，需走 metrics 视图查询），基于该字段的下游查询/告警会失效。
- **Langfuse 数据目录属主**：dockerd 以 root 创建 `data/{minio,clickhouse,clickhouse-logs}`，而 minio 跑 uid 65532、clickhouse 声明 `user: 101:101`，首启前需手动 `chown`。将来 `down -v` 重建需重复这一步。
- **两条验收未覆盖**（真实流量下这两条代码路径从未执行，目前只有单测保障，建议在非生产实例补定向验证）：
  - **多 attempt 归属与 denylist**：本部署 `RetryTimes=0`，attempt 循环上限恒为 1，近 3 天 47,919 条日志中多渠道 0 条；构造需改渠道设置，触碰线上红线。
  - **cache_creation / audio 分桶**：部署内无 Anthropic 语义渠道（7 天 0 条，`claude-opus-5` 实测被映射到 OpenAI 兼容上游），近 30 天 19 个模型中无音频模型。

## 6. 上线前验证结果

| 项 | 结果 |
| --- | --- |
| `go test` 分包（langfuse / langfuseconfig / langfuse_setting / relay·constant） | 全绿 |
| `go test -race ./service/langfuse/...` | 无竞争 |
| 包边界（依赖闭包排除自身） | OK，`new-api/service` 依赖只有 `service/langfuse` 自身 |
| `go build ./...` / `go test ./...` | 90 包 0 失败 |
| `cd relaykit && GOWORK=off go build/test ./...` | 通过 |
| `bun run typecheck` / `bun run build` | 通过 |
| `bun run lint` / `bun test` | **红，但与本分支零交集**：lint 364 error 分布在 163 个既有文件；`bun test` 因 34 个文件用 `node:test` 而 Bun 1.3.14 的 shim 在多文件同跑时误判嵌套 `describe`（只跑 4 个 langfuse 测试文件为 69 pass / 0 fail）。另 `web/src/features/keys/components/__tests__/api-key-group-cell.test.tsx` 单跑也失败 3 条。三项均为既有技术债，建议另开工单。 |

> 计划里抄自 plan-8 的包边界命令有缺陷已就地修正：`-run TestPackageBoundaries` 在本仓库无对应函数（`-run` 空匹配会打印 `PASS` 造成假绿），且其 grep 模式含 `new-api/service` 会匹配被测包自身而永远输出 `VIOLATION`。

## 7. 压力测试（2026-08-15 深夜，模型 `deepseek-v4-flash-0731`）

审计口径的核心问题是"会不会漏"。用专用令牌 `langfuse-stress-20260815`（用后即删）跑了三个阶段，全程 `sample_rate=1.0`、4 MiB 审计档。

**Phase A — 正文尺寸边界**（顺序发送，`max_tokens=1`）：

| 请求体 | 上游 HTTP | 耗时 | Langfuse 捕获字节 | `input_scan_truncated` |
| --- | --- | --- | --- | --- |
| 102,299 B | 200（22,795 tok） | 1.0 s | 102,291 | false |
| 1,048,475 B | 200（233,056 tok） | 11.5 s | 1,048,467 | false |
| 3,145,627 B | 200（699,089 tok） | 48.0 s | 3,145,619 | false |
| 5,242,779 B | 400（超 1M 上下文） | 3.9 s | 4,194,282（= 4 MiB 上限） | **true** |

3 MB 正文完整入库是这次抬上限的直接目的；5 MB 那条同时验证了截断标志与错误请求仍被记录（`level=ERROR`）。

**Phase B — 小正文高并发**：180 请求 / 并发 60 / 正文约 2 KB → 全部 HTTP 200，4.6 s 完成，**39.5 req/s**（生产峰值 2.4 req/s 的 16 倍）。

**Phase C — 大正文并发**：24 请求 / 并发 8 / 正文 1 MiB → 全部 HTTP 200，237 s。

**完整性核对**：

| 指标 | 值 |
| --- | --- |
| 发出请求 | 4 + 180 + 24 = **208** |
| Langfuse root span | **208**（零遗漏） |
| `capture_state=full` | 208 / 208（无预算降级） |
| 输入被截断 | 1（即故意超限的 5 MB） |
| 捕获正文总量 / 单条最大 | 34.0 MB / 4,194,282 B |
| new-api 计费记录 | 207（少的一条是被上游 400 拒绝的 5 MB 请求，无扣费，符合预期） |
| 导出器计数（runtime v2 退休汇总） | `materialized=552 exporter_received=552 exported=552 failed=0 queue_dropped=0` |

**结论**：在 16 倍于生产峰值的速率、以及 8 路并发 1 MiB 正文下，捕获与导出**零丢弃、零降级**。

## 8. 审计完整性的剩余缺口

参数已经调到"正常运行不漏"，但有一类缺口不是调参能消除的，需要知悉：

1. **Langfuse 不可用期间、以及 new-api 自身重启时，在途的 span 会丢**。导出器是内存队列 + 有界重试，设计上"绝不阻塞 relay"，因此没有本地持久化缓冲。实测 Langfuse 停机 50 秒，窗口内 7 个请求有 3 个 trace（6 span）丢弃；08-16 换镜像重启也丢了 1 条（`202608161130528060176708268d9d69IJM8JRD`，重启瞬间正在进行的流式请求，new-api 日志有、Langfuse 无）。**每次换镜像都要按这个量级预期。** 若审计要求"零丢失"，需要在 new-api 与 Langfuse 之间加一层带磁盘持久化队列的 OpenTelemetry Collector（`otlpreceiver` 支持自定义 `traces_url_path`，可原样接住 `/api/public/otel/v1/traces`），由它负责断点续传。
2. **超过 4 MiB 的请求正文仍会截断**（指输入侧）。7 天真实流量中无此类请求（最大 71.7 万 token ≈ 3.2 MB）。继续抬需要同时抬 `LANGFUSE_OTEL_MAX_SPAN_BYTES`——08-16 实测该值只触发告警不拦截（见 §9），所以不是硬墙，但会让一个原版 Langfuse 开始记 warn 日志。
   - ~~流式响应超过 512 KiB 原始 SSE 会丢最终答案~~ —— 08-16 已修复，见 §9。
3. **`/v1/embeddings` 与 `/v1/rerank` 不产生 trace**（7 天各 86 / 85 条，占 0.14%）。`formatSupported` 只放行 OpenAI ChatCompletions、Claude Messages、OpenAI Responses、Gemini 四类。若审计范围包含嵌入/重排的输入文本，需要扩展该白名单。
4. §5 里那两条"真实流量下从未执行过"的代码路径（多 attempt 归属、Anthropic cache/音频分桶）依然只有单测保障。

## 9. 2026-08-16：生产对账与流式截断修复

上线满一天后按审计口径做了一次全量对账，发现一个 §7 的压测没能暴露的缺口，当天修复并重新上线。

### 9.1 对账方法与结果

`DeriveTraceID`（`service/langfuse/idgen.go:19`）是确定性的 `SHA256(request_id)[:16]`，`logs` 表又有 `request_id` 列，所以两库可以逐条精确对账，不靠时间窗猜：

```sql
-- Langfuse 侧（ClickHouse，events_only 模式下读 events_full）
SELECT metadata_values[indexOf(metadata_names,'request_id')]
FROM events_full WHERE has(metadata_names,'attributes.langfuse.internal.as_root')
-- new-api 侧
SELECT request_id FROM newapi.logs WHERE type IN (2,5)
-- 推导关系可直接在 ClickHouse 里验：
--   trace_id = lower(hex(substring(SHA256(request_id),1,16)))
```

配置定型（08-15 16:30 UTC）之后到 08-16 11:00 UTC，**117 个连续 10 分钟桶全部 100.0% 覆盖**，5,319 条请求里只差 6 条 embedding/rerank（§8.3 的已知设计限制）。反向也干净：Langfuse 里没有任何一条 trace 在 new-api 日志里找不到对应。

16:30 之前的 296 条未采集是上线过程本身造成的——15:14 前尚未启用，15:35–16:25 处于 §1 提到的 `sample_rate=0.1` 试验期，覆盖率在那两段分别是 0% 和 5%–15%，与采样率吻合。

### 9.2 发现的缺口：流式响应丢的正是最终答案

稳定窗口内 5,269 条 trace 有 **43 条 `content_truncated=true`**，全部 `is_stream=true`。其中 **39 条的 `content` 字段完全为空**——不是"答案被截了一截"，是**一个字都没有**：

| 模型 | 条数 | `content` 为空 | reasoning 存了 | content 存了 |
| --- | --- | --- | --- | --- |
| llm-lite | 31 | 30 | 231,648 B | **365 B** |
| deepseek-v4-flash-0731 | 11 | 8 | 219,671 B | 36,541 B |
| llm-prime | 1 | 1 | 26,092 B | 0 B |

对照组（未截断的流式）里 `content` 为空的 1,012 条中有 988 条带 `tool_calls`，属正常；这 42 条截断的里连 `tool_calls` 都没有。

**根因是两层：**

1. `CaptureWriter` 缓冲的是**带帧的原始 SSE 字节**，聚合是流结束后在这个缓冲区上跑的。实测框架开销约 **67 原始字节 / 输出字符**（每 token 一帧，每帧一整个 chunk JSON 信封），所以 512 KiB 只换回约 7,800 字符正文。触发阈值约 2,400 completion token（观测最小值 2,439）。
2. **reasoning 先于 content 流出**，预算被推理过程吃光时，答案的 delta 一个都还没到。这就是为什么丢的恰恰是最想留的那部分。

`max_response_bytes` 当时被卡在 512 KiB 不是偶然：`Validate` 把**单 span 包络**和**单请求内存预留**当成同一个表达式 `2×content+response` 校验，content 一到 4 MiB，包络 9,000,000 就只剩 611 KiB 留给缓冲区。但原始 SSE 字节被 worker 聚合成 output 后就丢弃了，聚合结果由 `max_content_bytes` 约束——**那些字节从来没进过 span**。把内存量算进了 span 包络，这是这个缺口的直接来源。

### 9.3 修复前对 Langfuse 上限做的实测

抬上限之前先验证不违背 Langfuse 的设计。三层证据：

- **官方文档**：[API limits](https://langfuse.com/faq/all/api-limits) 自托管写明 "No hard limits"（Cloud 是 5MB/请求），对 observation 正文大小**零建议、零劝阻**；[Scaling](https://langfuse.com/self-hosting/configuration/scaling) 唯一提到大正文的地方在 "Increasing Disk Usage"，把它当**容量与保留策略问题**处理，给的是 retention policy / blob 生命周期 / ClickHouse TTL。
- **代码演进方向**：读侧上限 v3 是写死的 `PAYLOAD_SIZE_LIMIT = 4e6`，本部署跑的 4.2.0 已换成 env `LANGFUSE_API_TRACE_OBSERVATIONS_SIZE_LIMIT_BYTES`，**默认 `8e7` = 80 MB**。写侧 `LANGFUSE_OTEL_MAX_SPAN_BYTES` 默认 `95e5` = 9,500,000，schema 是 `.positive()` 无上限。
- **本机实测**（合成 OTLP span，正文尾部埋标记逐条校验，测完已按 §9.5 清除）：

  | 正文 | 落库字节 | 尾部标记 | Langfuse 反应 |
  | --- | --- | --- | --- |
  | 1 MB / 8 MB / 9.4 MB | 完整 | ✓ | 无 |
  | 10 MB | 10,485,756 | ✓ | `warn "OTEL oversized span detected"` |
  | 20 MB | 20,971,516 | ✓ | 同上 + web `warn "OTEL request body exceeds 16MB"` |

  **超过 `LANGFUSE_OTEL_MAX_SPAN_BYTES` 只是告警，不丢弃、不截断。** 那个 9,500,000 是可调阈值，不是协议常量——我们把它固化成了自己的硬上限。

- **UI 可读性**（无头浏览器实测）：三条大 trace 加载 2.4–2.9 s、堆内存 96–134 MB、无崩溃。Langfuse 对大字符串有**一等公民的处理**：页面显示 `Large string — 4.2M characters, truncated to keep the tab responsive` 加一个 **Download full value** 按钮。点下载实测拿到真实 trace 的 4,194,282 B（141 ms）与 20 MB 合成 trace 的 20,971,516 B（346 ms），尾部标记完好。**它不是勉强容忍大正文，是专门为大正文建了预览 + 完整下载的路径。**

### 9.4 改动与上线

代码 commit `0b05ce5c`（rebase 后为 `84db94f6`），首次上线镜像 `new-api:langfuse-0b05ce5c`（`fd872dd9091a`）。当天并入远端分支后重新构建部署，见 §9.6。

- `setting/langfuse_setting/config.go`：拆开两个预算的校验（span 包络与队列规划用 `2×content`，预留只受 `in_flight` 约束）；`maxResponseBytes` 上限 8 MiB → 64 MiB；包络检查改为编译期声明（理由见 §3）。
- 前端 `langfuse-schema.ts` 镜像同步；`langfuse-capacity.ts` 新增 `spanBodyBytes`，队列规划从 reservation 切到 span body（否则 64 MiB 缓冲会让"导出中的 span 正文"虚报到 9 GiB）；UI 输入框 `max` 属性与 7 个语种的三条文案同步。
- 上线：`docker compose up -d --no-deps new-api`（11:33:13 UTC），约 1 分钟 healthy；`PUT /api/option/langfuse` 把 `max_response_bytes` 设为 67108864、`max_in_flight_capture_bytes` 设为 34359738368，回读确认；`langfuse runtime version 1 retired, drain complete: materialized=4 exported=4 failed=0 queue_dropped=0`。
- 重启代价：丢 1 条在途 trace，已记入 §8.1。重启后至 13:40 UTC 的 **265 条请求 100% 有 trace**。

**上线后的验证仍不完整**：低谷期没有等到超过旧阈值（约 2,400 token）的流式响应。已观测到的最大值是一条 1,499 token 的流式 deepseek（`content` 4,940 B + reasoning 1,022 B，`content_truncated=false`）和一条 4,732 token 的**非流式** llm-lite（`content` 8,280 B + reasoning 7,682 B，完整）——两条都不经过出问题的那条路径。**要在高峰期（16:40–02:00 UTC）复核一次**：查 `content_truncated=true` 应恒为 0，且 completion_tokens > 3,000 的流式请求 `content` 非空。

### 9.5 对账中踩到的坑

- **root span 与 generation span 携带的字段不同**：`usage_details` / `cost_details` 只在 generation span 上，root span 恒为空。按 root span 查 usage 会得到"全空"的假象，误判成回归。区分靠 `has(metadata_names,'attributes.langfuse.internal.as_root')`。
- **span 命名**：root 是 `relayFormat + " " + originModel`（如 `openai deepseek-v4-flash-0731`），generation 是渠道名 + 模型（如 `[H200] Deepseek V4 Flash deepseek-v4-flash-0731`）。别按名字前缀猜哪个是 root。
- **测试数据清理**：§9.3 的 5 条合成 trace 写在 `environment=size-test`（与 `production` 隔离，不污染审计集），验证后用 `DELETE /api/public/traces`（Basic 认证，body `{"traceIds":[...]}`）删除，实测该接口在 v4 仍可用，返回 `Traces deleted successfully`；删后 `environment=size-test` 剩 0 行，production 11,708 行未受影响。

### 9.6 并入远端分支后重新部署

§9.4 那次上线的镜像是从一条**落后于远端**的本地分支构建的。推送时才发现 `feature/langfuse-tracing` 已经分叉：本机自 `750452c0` 推送后就没再 fetch，而在这之后 7.5 小时（08-15 07:05–09:45 UTC）另一个环境往同一分支推了 4 个提交。两条线都从 `750452c0` 出发，互不知情。

**运维后果**：`new-api:langfuse-0b05ce5c` 缺 `7a175d14 fix(langfuse): classify an attempt by its error, not by the provider's code`——一个 `service/langfuse` 的真实修复。所以那个镜像只在生产上跑了约 4 小时就被替换。

整合方式是 rebase 到远端之上（9 个提交一次都没推过，重写无风险），冲突只有一处：双方各自新建了 `docs/internal/e2e/2026-08-15-langfuse-e2e-report.md`，内容是两份不同的报告。本机那份改名为 `2026-08-15-langfuse-8850-traffic-acceptance.md`，远端那份保持原路径。两份报告与两份台账现在互相交叉引用，说明各自验的是什么。

另外修了一处 git 看不见的破坏：远端的 `service/langfuse/otlp_envelope_test.go` 里 `queuedSpanBytes()` 写死 `2*content+response`，正是本次删掉的混淆模型；它那张"per-field 边界"表也已过期两轮（content 写 1 MiB、response 写 8 MiB）。改成 `2*content` 并把两行边界调到真实上限后，记录到的最大 span protobuf 从约 2 MB 变成 **8,389,635 B**，仍在 9,000,000 包络内——旧表把入口要承受的尺寸低估了 4 倍。代价是该包测试从约 9s 变成约 36s。

**重新部署**：镜像 `new-api:langfuse-b8120389`（`6f52df4326b4`），15:38:03 UTC 启动，约 1 分钟 healthy。

- **配置无需重下**：两个 option 存在库里，新校验器照常接受，重启后回读 `max_response_bytes=67108864`、`max_in_flight_capture_bytes=34359738368` 均在位，`secret_key_configured=true`。
- **本次重启零丢失**：窗口内 3 个请求（15:37:06 / 15:37:08 / 15:38:08）全部有完整的 root + generation 双 span。与 §9.4 那次丢 1 条的差别在于这 3 条都是短的非流式请求，能在进程退出前跑完并 drain 完；§8.1 那条限制本身没有改变。
- 重启后至 15:47 UTC 的请求 100% 有 trace。


## 10. 2026-09-09 rc.36 镜像上线

- 源码：`internal-custom` / `2422942fc`，包含合并提交 `a72e8c116`，上游基线 `v1.0.0-rc.36` / `ea7cb0ba4`。补丁取舍见 [rc.36 同步记录](../sync-rc36-2026-09-09.md)。
- 旧镜像：`new-api:rc30-d921bc998`，image `sha256:3cf5fe1d624b5bd5c5281129a7bed8bf61880dd7a81fbbe02193c3b925648e3d`，仍保留本地。
- 新镜像：`new-api:rc36-2422942fc`，image `sha256:82eaafb9b0fe2d9cb1ad77ed5d72ffb93ec47a583a57fafc3a893bd49436c9e2`。
- 用 `git archive HEAD` 导出干净的构建上下文到 `/tmp/new-api-rc36-image-2422942fc`，仅在构建上下文写入 `VERSION=v1.0.0-rc.36-internal-2422942fc`。仓库 VERSION 和用户未跟踪文件不变。沿用仓库 Dockerfile 的固定 digest 多阶段构建，注入 OCI revision/version 标签。构建日志 `/tmp/new-api-rc36-image-build.log`。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/rc36-20260909/`。包含 `compose.before.yaml`、PostgreSQL 完整逻辑备份 `postgres-before.dump`（429543992 字节，`pg_restore --list` 成功）、`postgres-contents.txt`、ClickHouse schema、切换前容器 ID；目录权限 700、文件 600。ClickHouse 原有日志数据没有导出副本；本次启动创建独立 audit 表。
- 仅将 `/home/flintylemming/appdata/8850-new-api/compose.yaml` 中应用服务的 image 替换为新 tag，保留 `pull_policy: never`、端口、挂载、网络和配置。
- 执行 `docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`。应用于 10:07 UTC 启动，数据库迁移及服务初始化约 2.5 秒完成，随后 healthcheck healthy。
- 验证：`http://127.0.0.1:8850/api/status` 返回 success=true、version=`v1.0.0-rc.36-internal-2422942fc`；首页和 HTML 引用的 7 个静态资源 HTTP 200。新容器 `02e90d30a67a`，重启次数 0。PostgreSQL、ClickHouse、Redis、8858 Langfuse web/worker 的容器 ID 与切换前一致。
- 本次执行构建、迁移、健康及静态资源验证，没有发起付费模型探测或重新进行 Langfuse E2E。代码级回归与三数据库矩阵见同步记录。本次部署已授权执行；没有推送 Git 或镜像到远端。

回滚应用镜像：将 compose 的 `image: new-api:rc36-2422942fc` 改回 `image: new-api:rc30-d921bc998`，再执行同一 `up -d --no-deps --wait` 命令。不要自动恢复数据库备份：升级期间新写入的数据需要保留，schema 降级应单独核对；完整逻辑备份是恢复依据，不是无损即时回滚的承诺。


## 11. 2026-09-12 重置卡 + 缓存统计口径镜像上线

- 源码：`internal-custom` / `e6b8fc10d`（merge 提交），在 rc36 镜像（`2422942fc`）之上新增 21 个提交：订阅重置卡全链路（model/controller/web，12 个提交，`feat/subscription-reset-card` 已全部并入）+ 用量统计缓存口径（`feature/usage-stats-cache-caliber`，5 个提交，本次以 `--no-ff` 并入，冲突仅 2 个自动生成的 i18n untranslated 报告，已用 `bun run i18n:sync` 重新生成解决）。
- 旧镜像：`new-api:rc36-2422942fc`，image `sha256:82eaafb9b0fe2d9cb1ad77ed5d72ffb93ec47a583a57fafc3a893bd49436c9e2`，仍保留本地。
- 新镜像：`new-api:rc36-e6b8fc10d`，image `sha256:a63c1c2698c3ab36c97ef7ebf0352ae6dbcf4ad17d0d8f7f77e31c826cf36dd2`。沿用 §10 方式：`git archive HEAD` 导出干净上下文到 `/tmp/new-api-rc36-image-e6b8fc10d`，仅上下文内写入 `VERSION=v1.0.0-rc.36-internal-e6b8fc10d`，注入 OCI revision/version 标签。构建日志 `/tmp/new-api-rc36-image-build-e6b8fc10d.log`。
- 数据库验证（部署前彩排）：生产 PG（postgres:15，8851）上建 `newapi_migtest` 库并导入生产 schema-only 拷贝（37 表）；用本次代码本地构建的二进制连该库启动两次（幂等），均一次迁移成功无报错。结果：仅新增 `subscription_reset_cards` 表（含 pkey + 2 个普通索引）；public schema 的 UNIQUE 约束与生产完全一致（生产侧 pgloader 遗留 `idx_<id>_*` 约束未被触碰）；彩排库多出的 `audit_logs` 系彩排未设 `LOG_SQL_DSN` 导致审计表落到主库，生产走 ClickHouse 不受影响。彩排后 `newapi_migtest` 已删除。本次无 go.mod/go.sum 变更，无 GORM/驱动版本变化。
- 合并后回归：`go build ./...` 通过；`go test ./service/ ./setting/... ./model/ ./controller/` 全绿；前端 typecheck 通过、受影响测试（caliber 2 文件 5 用例、reset-card 2 文件 5 用例）通过、`bun run build` 成功。`bun run lint` 有 2 个上游既存 error（`scripts/sync-i18n.mjs`、`src/features/rankings/index.tsx`），与本次变更无关，未处理。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/rc36-e6b8fc10d-20260912/`。包含 `compose.before.yaml`、PostgreSQL 完整逻辑备份 `postgres-before.dump`（434487782 字节，`pg_restore --list` 成功，722 个对象）、`postgres-contents.txt`、切换前容器 ID；目录权限 700、文件 600。ClickHouse 数据未导出（本次不变更日志库）。
- 仅将 `/home/flintylemming/appdata/8850-new-api/compose.yaml` 中应用服务的 image 替换为新 tag，其余配置不动。执行 `docker compose -f ... up -d --no-deps --wait --wait-timeout 180 new-api`。应用于 10:46 UTC 启动，迁移约 2 秒完成，healthcheck healthy。
- 验证：`/api/status` 返回 version=`v1.0.0-rc.36-internal-e6b8fc10d`；生产库确认 `subscription_reset_cards` 已建；首页与 7 个静态资源 HTTP 200；新容器 `6f82c4b263f0`，重启次数 0；PostgreSQL、ClickHouse、Redis 未被重建。未发起付费模型探测；重置卡端到端核销未在真实数据上演习。本次部署已授权执行；没有推送 Git 或镜像到远端。

回滚应用镜像：将 compose 的 `image: new-api:rc36-e6b8fc10d` 改回 `image: new-api:rc36-2422942fc`，再执行同一 `up -d --no-deps --wait` 命令。注意：回滚镜像不会删除已创建的 `subscription_reset_cards` 表（旧代码不感知该表，保留无害）；数据库逻辑备份是恢复依据，不是无损即时回滚的承诺。


## 12. 2026-09-14 镜像发布改走 GHCR（重置卡持卡人用户名）

**这一节改的是"镜像从哪来"，不是一次上线记录。** 截至写下本节，镜像尚未构建、尚未部署，没有 digest 可记；实际上线后另起一节按 §10/§11 的格式补。

- 代码：重置卡管理列表展示持卡人用户名（原来只有 `user_id`）。分支 `claude/reset-card-list-display-7d7qek`（`286e1bd`）已 `--no-ff` 合入 `internal-custom`，合并提交 `fcf8e49`，已推送远端。后端 `SubscriptionResetCard` 新增瞬态字段 `Username`（tag 为 `gorm:"-"`，只序列化不落库），由 `GetAllSubscriptionResetCards` / `SearchSubscriptionResetCards` 按当前页批量补全；**无表结构、无迁移、无索引变更**，回滚镜像不涉及 schema 处理。
- 发布方式变更：`.github/workflows/docker-build.yml`（tag 触发）与 `.github/workflows/docker-image-branch.yml`（手动指定分支）原本推上游的公开仓库 `calciumion/new-api`，本 fork 既没有推送权限，推上去也不合适。两个 workflow 均改为推本仓库自己的 GHCR：`ghcr.io/flintylemming/new-api-enterprise`。镜像名由 `$GITHUB_REPOSITORY` 小写化后拼出，不再硬编码。
- 认证与权限：登录从 `secrets.DOCKERHUB_USERNAME` / `DOCKERHUB_TOKEN` 换成 `ghcr.io` + `github.actor` + 内置 `secrets.GITHUB_TOKEN`，**不再需要配置 Docker Hub secrets**。构建与 manifest 两个 job 都补上了 `packages: write`（manifest job 原先只有 `id-token: write`，推 GHCR 会 403）。cosign keyless 签名保留，签名同样写进 GHCR。
- tag 规则不变：分支构建产出 `<分支名>`（如 `internal-custom`）与 `<分支名>-<日期>-<短 sha>`（如 `internal-custom-20260914-fcf8e49`）两个 manifest，外加每架构的 `-amd64` / `-arm64`；tag 构建产出 `<tag>` 与 `latest`。
- 部署机取镜像：GHCR 包随私有仓库默认私有，8850 那台机器需要先 `docker login ghcr.io -u <用户名> -p <PAT>`（PAT 至少 `read:packages`），再 `docker pull ghcr.io/flintylemming/new-api-enterprise:<tag>`。compose 里 `pull_policy: never` 是按本机构建镜像设的，改用 GHCR 后要么先手动 `docker pull` 再保持 `never`，要么把该服务的 `pull_policy` 放开；两者都不要顺手改动其他服务。
- §10/§11 的本机 `git archive` + `docker build` 方式继续有效，作为 CI 不可用或不想走 registry 时的兜底；那种方式产出的 tag 形如 `new-api:rc36-<短 sha>`，与 GHCR 的 tag 命名不冲突。
- 本次没有触发任何构建：远程会话的出网策略拒绝了 Docker Hub 的 blob CDN（`production.cloudfront.docker.com:443` 返回 403），基础镜像拉不下来，本地构建在第一层就失败，因此镜像改由 CI 或部署机产出。

**首次 GHCR 构建（2026-09-14 14:29–14:37 UTC）**：手动触发 `Publish Docker image (manual branch)`，输入分支 `internal-custom`，源码 `5564680`（即上面 `fcf8e49` 加本次 workflow 改动）。[run 34855970732](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/34855970732) 四个 job 全部成功：arm64 约 4 分 20 秒、amd64 约 6 分 20 秒（首次构建无 gha 缓存），manifest 合并与 cosign 签名正常。产出 tag：

- `ghcr.io/flintylemming/new-api-enterprise:internal-custom`
- `ghcr.io/flintylemming/new-api-enterprise:internal-custom-20260914-5564680`
- 以及两者的 `-amd64` / `-arm64` 单架构 tag

各架构 image digest 见该 run 的 summary。GHCR 登录、推送、`packages: write` 权限、cosign keyless 签名均已在真实运行中验证通过，不再需要 Docker Hub secrets。**镜像尚未部署到 8850**，本次只做构建。


## 13. 2026-10-13 rc.44 镜像构建

**这一节只记镜像构建，8850 未部署。** 同步内容与部署前注意事项见[总台账 rc.44 节](../README.md#2026-10-13-同步上游-v100-rc44)。

- 源码：上游 `v1.0.0-rc.44` 合并提交 `04f2b55c5`、台账 `a9fddc117`；合并后独立复核发现表达式计费的重复计费问题，修复提交 `e886f45ac`、台账 `bd8600f7b`。均已推送 GitHub `enterprise` 的 `internal-custom`（`main` 同步快进到 rc.44），GitLab 未推送。
- 构建方式同 §12：`gh workflow run docker-image-branch.yml -R FlintyLemming/new-api-enterprise --ref internal-custom -f branch=internal-custom`。
- 第一次：[run 38371351755](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/38371351755)，源码 `a9fddc117`，08:44:37–08:50:16 UTC，四个 job 成功（arm64 约 4 分 43 秒、amd64 约 5 分 1 秒）。产出 `:internal-custom-20261013-a9fddc1`（多架构 `sha256:41e30b8abd09c8ff8ed186b43573487978a376f8f33f9021b2b00c61fb5c584e`；amd64 `sha256:1f96c7dcd33d7d2f205105c7e7126202441cd8d960291273a205058bcb8e58e0`，arm64 `sha256:57d4b216205eb0b54df03a848b6c8c875eff2bc619f34d5026ad20c571f269bc`）。**这一版含上述计费问题，不要部署。** 它推的 `:internal-custom` 已被第二次构建覆盖。
- 第二次：[run 38372695882](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/38372695882)，源码 `bd8600f7b`，08:56:00–09:02:26 UTC，四个 job 成功（arm64 约 5 分 26 秒、amd64 约 5 分 43 秒）。产出：
  - `ghcr.io/flintylemming/new-api-enterprise:internal-custom`
  - `ghcr.io/flintylemming/new-api-enterprise:internal-custom-20261013-bd8600f`
  - 两者是同一个多架构清单 `sha256:51f39a7d8ef0b588f70cc474e33bbd2570f4328c7f2868482753b3b6d2fdd149`，另有各自的 `-amd64`（`sha256:67335d44206f84560545f27dae1499c9ef9938622695c25b40e3b0a7f9a53271`）/ `-arm64`（`sha256:d88648b551e1c89b0561fb5ced4a9ccd51ce19c29de05c131ca92ac6f2e1c011`）单架构 tag；cosign 签名正常。
- 部署前（未执行）：沿用 §11 先在生产 schema-only 拷贝上彩排两次启动，重点看 rc.38 起对遗留单列 UNIQUE 约束的自动处理；做 PostgreSQL 逻辑备份；镜像取法和 `pull_policy` 注意事项同 §12。构建需要的 Go 1.26 已由上游 Dockerfile 处理，本机 `git archive` + `docker build` 兜底方式仍可用。


## 14. 2026-10-15 rc.44 镜像上线

- 镜像：`ghcr.io/flintylemming/new-api-enterprise:internal-custom-20261013-bd8600f`，即 §13 第二次构建（多架构清单 `sha256:51f39a7d8ef0b588f70cc474e33bbd2570f4328c7f2868482753b3b6d2fdd149`，本地 image `sha256:56b78ce0857ccbe4199477d66901463f96d7507acd3050567f4060abb31f5dd2`，revision `bd8600f7b`）。本机没有 GHCR 登录，匿名 `docker pull` 成功。
- 旧镜像：`new-api:rc36-e6b8fc10d`（`sha256:a63c1c2698c3ab36c97ef7ebf0352ae6dbcf4ad17d0d8f7f77e31c826cf36dd2`）仍保留本地。compose 在 2026-09-15 已改成浮动 tag `:internal-custom`（本地那份是 9/14 首次 GHCR 构建 `5564680`），但当时没有重建容器，生产一直运行 rc36-e6b8fc10d。本次改为固定带日期的 tag。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/rc44-bd8600f-20261015/`（目录 700、文件 600）。包含 `compose.before.yaml`、`containers-before.txt`、PostgreSQL 完整逻辑备份 `postgres-before.dump`（289001194 字节，`pg_restore --list` 854 项）、`schema-before.sql`、`rowcounts-before.txt`、`option-keys-before.txt` 及彩排日志和 schema 快照。ClickHouse 未导出：日志库建表是 `IF NOT EXISTS`，`Log` / `AuditLog` 模型与 rc.36 相同，本次没有 schema 变化。
- 彩排（与生产隔离）：建 `--internal` 网络（无外网出口，彩排实例不会调用真实上游或发信），起临时 `postgres:15`（15.17，与生产同版本），恢复上面的完整备份。生产库里另有 `leycode` schema，给 `leycode` 角色的 129 条授权因角色不存在报错；忽略权限和属主后 schema 与生产一致，7 张关键表行数一致。
  - 新镜像连续启动两次：迁移约 3 秒，2.9 秒就绪，无报错；两次 schema 完全一致。变化只有：新增 `user_access_tokens` 表、`passkey_credentials.rp_id` 列，`task_plugins.icon` 由 `varchar(524288)` 改为 `text`，`options` 新增 `LegacyAccessTokenRetireAt`。没有删除任何约束（rc.38 的遗留约束处理在本库没有可处理对象）。彩排未配 `LOG_SQL_DSN`，因此在主库建了 `audit_logs`，生产不会。
  - 回滚演练：用旧镜像 `rc36-e6b8fc10d` 启动已迁移的彩排库，正常就绪，只把 `task_plugins.icon` 改回原类型。
  - 第一次启动彩排实例时沿用了生产的 `--log-dir /app/logs`，镜像内没有该目录而退出（生产靠挂载卷存在），补 tmpfs 后正常，与迁移无关。彩排容器、网络和临时凭据已删除。
- 切换：compose 只改 image 行，保留 `pull_policy: never`、端口、挂载、网络和环境变量。执行 `docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`（13:51:05–13:51:54 UTC）。新容器 `69e88c8fac86` 于 13:51:23 UTC 启动，主库迁移约 2 秒，2.7 秒就绪，healthy，重启 0 次。PostgreSQL、ClickHouse、Redis 和 Langfuse 容器未重建。
- 验证：
  - `/api/status` 返回 success=true、version=`internal-custom-20261013-bd8600f`；首页与 6 个静态资源 HTTP 200。
  - 生产库新增对象与彩排一致；public 下 38 个主键、4 个唯一约束（只多了 `user_access_tokens_pkey`），`leycode` schema 未变。
  - 切换后约 6 分钟：relay 23 个 200、1 个 503。503 是用户 422 的某个客户端自 10-11 起每分钟请求一次 `vip` 分组不可用的 `deepseek-v4-flash-0731`（每天 1440 次），与升级无关。ClickHouse 写入 37 条消费日志，全部带 `duration_ms`；Langfuse 收到 35 条 trace（切换前 10 分钟为 42 条）。
  - Exchange Key 近三天约每天 100 次调用，观察窗口内还没有调用；没有为此主动发测试请求。未发起付费模型探测。
- 新版启动提示：`TRUSTED_PROXIES` 未设置（沿用兼容默认，信任回环和私网代理，客户端 IP 判定与旧版一致）；`SESSION_COOKIE_SECURE` 未设置。本次没有改 compose 环境变量。
- 旧版面板访问令牌：`root`、`dongkh`、`yuanhs`、`linxh` 4 个账号持有，2026-11-14 21:51（北京时间）之后会被拒绝，依赖它的脚本需在此之前改用具名访问令牌。

回滚应用镜像：将 compose 的 image 改回 `new-api:rc36-e6b8fc10d`，再执行同一 `up -d --no-deps --wait` 命令（彩排已验证旧镜像能在迁移后的库上启动）。新增的表和列保留无害；不要自动恢复数据库备份，它是恢复依据，不是无损即时回滚。


## 15. 2026-11-05 对话内 system 消息内联开关上线

- 源码：`62c9e13c8`（[feat-inline-claude-system-messages](feat-inline-claude-system-messages.md)），已推送 GitHub `enterprise` 的 `internal-custom`。
- 构建：[run 42013504870](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42013504870)，产出 `ghcr.io/flintylemming/new-api-enterprise:internal-custom-20261105-62c9e13`（多架构清单 `sha256:270514d68625a21c11ae2e1da65f7e18b164fbc86ecc55df8901d509236e6e2f`，revision 标签 `62c9e13c8`）。
- 无数据库迁移，未做彩排。compose 备份 `compose.yaml.bak-20261105-inline-sysmsg`，只改 image 行；channel 44 的 `setting` 加 `"inline_claude_system_messages": true`（SQL `jsonb ||`）。`docker compose up -d --no-deps --wait new-api` 后 healthy，`/api/status` 版本 `internal-custom-20261105-62c9e13`。
- 验证：zhangran 部署后暂无流量。取其会话 `6ba681da` 相邻三轮真实请求（Langfuse `events_full`），经 `InlineSystemMessages()` 改写后直连 vLLM：第 2、3 轮 cache_read 98304 / 99840，creation 1536 / 4288（改写前生产上同类请求 read ≈ 5.5k、creation ≈ 9 万+）。
- 同期 mucr（user 422）`client_gone` 增多始于 10:20 UTC，早于本次切换（10:53 UTC），与本次无关。
- 回滚：compose 改回 `:internal-custom-20261013-bd8600f` 后同一 `up -d` 命令；或只关掉 channel 44 的开关。


## 16. 2026-11-05 流式"完成后客户端断开"误记 client_gone 修复上线

- 源码：`ea09002bc`（[fix-stream-client-close-after-complete](fix-stream-client-close-after-complete.md)），已推送 GitHub `enterprise` 的 `internal-custom`。
- 构建：[run 42044126246](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42044126246)，四个 job 全部成功，产出 `ghcr.io/flintylemming/new-api-enterprise:internal-custom-20261105-ea09002`（本地 image `sha256:fcc226a16131f4947561a533c15e716398c5fc075c30b0423733f4800847b63f`，revision 标签 `ea09002bc`）。
- 无数据库迁移，未做彩排。compose 备份为 `compose.yaml.bak-20261105-stream-client-close`，只改了 image 行。14:28:25–14:29:09 UTC 执行 `docker compose up -d --no-deps --wait new-api`，结果 healthy，`/api/status` 版本为 `internal-custom-20261105-ea09002`。
- 验证：切换后约 5 分钟内，mucr 的 49 条流式消费日志全部是 `end_reason=eof`、`status=ok`、`response_status=completed`，全站流式日志没有出现 `client_gone`。切换前同一用户约 30% 记为 `client_gone`。cleanup 关闭上游连接时产生的 `scanner error: use of closed network connection` 仍会以 ERR 级别打印，这是预期行为。
- 回滚：把 compose 改回 `:internal-custom-20261105-62c9e13`，再执行同一条 `up -d` 命令。


## 17. 2026-11-06 打 tag `v1.0.0-rc.44-internal.20261106`

- 目的：把 §15、§16 两项改动固化为一个有版本号的 tag，走 tag 触发的 CI（此前两次都是手动分支构建）。
- 源码：`internal-custom` 上包含 `62c9e13c8`、`ea09002bc` 及本节台账的提交，tag 为轻量 tag，已推送 GitHub `enterprise`。
- 触发的 workflow：`Publish Docker image (Multi-arch)`（产出 `ghcr.io/flintylemming/new-api-enterprise:v1.0.0-rc.44-internal.20261106` 与 `:latest`，外加每架构 `-amd64` / `-arm64`）和 `Release (Linux, macOS, Windows)`（GitHub Release 附二进制）。tag 名含 `-`，`electron-build` 不触发。
- 与 8850 当前运行的 `:internal-custom-20261105-ea09002` 代码相同（差异仅为 `docs/internal/`），本次不切换 8850 的镜像。
- 构建结果（tag 指向 `df98e8f7d`）：Docker [run 42186516933](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42186516933) 成功，耗时 6 分 27 秒，`:v1.0.0-rc.44-internal.20261106` 多架构清单 `sha256:5a5ff0f37b17dcd4118ee1f9ef10dbe6ea85c8daab5bfb8192f2825ac21a6b16`。Release [run 42186516864](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42186516864) 三个 job 都成功，其中 Linux 跑了 27 分 50 秒。
- 同日另打了浮动 tag `internal-custom`，含义是“修改版的最新版”，当前指向 `0c5d6aebc`（比上面的 tag 多一个根 README 文档提交）。Docker [run 42187464544](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42187464544) 与 Release [run 42187464626](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42187464626) 都成功。`:internal-custom` 与 `:latest` 的多架构清单都是 `sha256:ba616ea797edcb97e8575c4d7c1ff0e33584e1ce0c62c3d30ce61367dab98c76`。
- **这个 tag 与分支同名**：本地推送要写全 ref，推分支用 `git push enterprise refs/heads/internal-custom`；更新 tag 用 `git tag -f internal-custom refs/heads/internal-custom && git push -f enterprise refs/tags/internal-custom`。手动分支构建也会写 `:internal-custom`，最后跑完的那次构建会覆盖前一次。


## 18. 2026-11-06 8850 改跑浮动 tag `:internal-custom`

- 镜像：`ghcr.io/flintylemming/new-api-enterprise:internal-custom`，是 §17 浮动 tag 的构建（多架构清单 `sha256:ba616ea797edcb97e8575c4d7c1ff0e33584e1ce0c62c3d30ce61367dab98c76`，本地 image `sha256:de453184bfed271ab23193e9173358a10cb3d9685e6c626dc77aa1895e632981`，revision `0c5d6aebc`）。代码与 §16 的 `ea09002` 相同，只多了文档提交。
- 无数据库迁移，未做彩排。compose 备份为 `compose.yaml.bak-20261106-internal-custom-tag`，只改了 image 行。`pull_policy: never` 保持不变，所以 tag 移动后要先手动 `docker pull ghcr.io/flintylemming/new-api-enterprise:internal-custom`，再执行 `docker compose up -d --no-deps --wait new-api`。本次 08:45:45–08:46:30 UTC 切换，结果 healthy，重启次数 0。
- 验证：`/api/status` 版本为 `internal-custom`（取 tag 名，不再带日期和 sha，要靠 image revision 标签确认具体版本），首页 HTTP 200。切换后 channel 44 出现的 `DeepSeek V4.1 supports text and image content only; got 'tool_reference'`（user 420）在切换前就以每小时约 10–20 次的频率存在，与本次无关。
- 回滚：把 compose 改回 `:internal-custom-20261105-ea09002`，再执行同一条 `up -d` 命令。

## 19. 2026-11-09 中国大陆节假日计价上线

- 改动：计费表达式 `is_workday(tz)` 与节假日日历同步任务，`d4e7f7c18`（[详情](feat-cn-holiday-workday.md)），外加根 README 提交 `446695161`。
- tag：轻量 tag `v1.0.0-rc.44-internal.20261109` 与浮动 tag `internal-custom` 都指向 `446695161`，已推送 GitHub `enterprise`（浮动 tag 用 `git push -f enterprise refs/tags/internal-custom` 移动）。
- 构建：dated tag 的 Docker [run 42551572781](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42551572781) 与 Release [run 42551572761](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42551572761)，浮动 tag 的 Docker [run 42551650107](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42551650107) 与 Release [run 42551650032](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/42551650032)，全部成功（Docker 约 4–5 分钟）。`:v1.0.0-rc.44-internal.20261109` 多架构清单 `sha256:f2eb8d6bb7cdb935af141b3174f1a3152fdb87f5b2cc6a6e310c0873b0e40b1b`；`:internal-custom` 与 `:latest` 均为 `sha256:79be5cd31b530f94f61a4e5cef1d423519dd287ec48b5ee8803ea731ddd53575`。
- 切换前把旧镜像在本地另打 tag `ghcr.io/flintylemming/new-api-enterprise:internal-custom-0c5d6ae`（`sha256:de453184bfed…`，revision `0c5d6aebc`）。`docker pull` 后本地 image `sha256:06c1798ed34bed87ee708280fd60c198d15e71037099b4b5b3480899d6a07d0a`，revision `446695161`。
- 无数据库迁移，未做彩排，compose 未改。02:39:07–02:39:50 UTC 执行 `docker compose up -d --no-deps --wait --wait-timeout 180 new-api`，容器 02:39:19 启动，healthy，重启 0 次；PostgreSQL、ClickHouse、Redis 未重建。
- 验证：`/api/status` 版本 `internal-custom`，首页 HTTP 200。`holiday_calendar_sync` 任务 02:39:22 UTC `succeeded`，覆盖 2011–2027 年，`changed=true`；`/api/holiday_calendar` 返回日历；启动后两分钟日志无错误。切换前已确认容器内可访问 `api.comm.miui.com`。
- 回滚：compose 的 image 改为 `:internal-custom-0c5d6ae`，再执行同一条 `up -d` 命令。`HolidayCalendar` option 与 `system_tasks` 里的新行旧版本会忽略，无需清理。

## 20. 2026-11-09 deepseek-flash / llm-prime 改用表达式内置节假日峰谷

- 目的：节假日维持谷价，判断规则与 7810 `model-dynamic-control` 的 ratio 模块一致（`Asia/Shanghai`，工作日 09:00–18:00 为峰，其余为谷；工作日按小米节假日日历，含调休；未覆盖年份按周一至周五）。此前由 7810 每 60 秒按峰谷改写 new-api 的表达式，现在由 new-api 表达式自己切换。
- 两个模型的表达式相同，价格沿用 7810 配置（阈值 256000，峰 3 / 10，谷 0.2 / 0.4）；tier 名由 `standard` / `long_context` 改为 `peak_*` / `off_peak_*`，日志可直接看出峰谷：

  ```
  is_workday("Asia/Shanghai") && hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? (len <= 256000 ? tier("peak_standard", p * 3 + c * 3) : tier("peak_long_context", p * 10 + c * 10)) : (len <= 256000 ? tier("off_peak_standard", p * 0.2 + c * 0.2) : tier("off_peak_long_context", p * 0.4 + c * 0.4))
  ```

- 上线前验证：Go 引擎与前端求值器按固定日期核对（10-01 国庆、09-20 周日调休、18:00、08:59、周六、长上下文），定价页列出四档，可视化编辑器原样往返。
- 7810：02:48 UTC 停容器，备份 `/data/model-dynamic-control.db.bak-20261109-ratio-off`（volume `7810-model-dynamic-control_model-dynamic-control-data`），用 `keinos/sqlite3` 把 `module_configs` 中 ratio 的 `enabled` 置为 `false`（version 10→11），`integrity_check` ok，启动后 healthy。switcher、autosub 不变。7810 只在启动时读配置，改配置需重启。
- 8850：`pg_dump` 备份 options 表到 `/home/flintylemming/appdata/8850-new-api/backups/holiday-pricing-20261109/options-before.sql`（目录 700、文件 600），单事务 `jsonb ||` 只改这两个 key（带"旧值仍为 7810 峰价表达式"的条件），其余 6 个模型不变；下一次 option 同步生效，无加载错误。
- 验证：`/api/pricing` 返回新表达式；02:50 UTC（北京 10:50，工作日）起 llm-prime 消费日志 `matched_tier=peak_standard`。
- 遗留：7810 最后写入的两个模型倍率（峰值 3）仍在 `model_ratio` 中，表达式计费下不生效。
- 回滚：用备份恢复两个表达式；如需恢复 7810 改写，把 ratio `enabled` 改回 `true` 并重启 7810。

## 21. 2026-11-09 rc.49 镜像构建与上线

- 构建：`690f79f96` 打轻量 tag `v1.0.0-rc.49-internal.20261109` 推到 `enterprise`，Docker run 42573353388 成功，Release run 42573353427 同时触发。按 `7bbbaf593` 的新流程，`:v1.0.0-rc.49-internal.20261109`、`:internal-custom`、`:latest` 是同一个多架构清单 `sha256:c4a8871986453a1f42472d486e966d484a5c6a0b69f45bbd04d8d297e73760d9`（本地 image `sha256:9330f754d92f…`，revision `690f79f96`）。此前的 `internal-custom` git tag 与同名 Release 已删除，不再使用。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/rc49-20261109/`（目录 700、文件 600）：`compose.before.yaml`、`containers-before.txt`、`image-before.txt`、PostgreSQL 完整逻辑备份 `postgres-before.dump`（423898039 字节，`pg_restore --list` 927 项）、`schema-before.sql`、`options-before-cc0.sql`（见 §22）。旧镜像在本地另打 tag `:internal-custom-4466951`（`sha256:06c1798ed34b…`，revision `446695161`）。ClickHouse 未导出：rc.45–49 没有改日志库表结构。
- 彩排：完整备份恢复到 `--internal` 网络里的临时 postgres:15（4 个恢复错误都是授予不存在的 `dsh_ro` 角色，只涉及权限），新镜像连续启动两次，schema 一致；主库变化只有 `quota_data` 新增 `cache_read_tokens` / `cache_creation_tokens`、`tokens` 新增 `allow_user_quota_query`，没有删除约束或索引（`audit_logs` 出现在彩排主库只是因为彩排未配 `LOG_SQL_DSN`）。新镜像与旧镜像在迁移后的库上都 4 秒就绪，`/api/status` 正常，回滚可行。彩排容器和网络已删除。
- 切换：compose 未改（仍为 `:internal-custom` + `pull_policy: never`）。先 `docker pull ghcr.io/flintylemming/new-api-enterprise:internal-custom`，06:44:42–06:45:18 UTC 执行 `docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`，新容器 `6db3c164c614` healthy，重启 0 次；PostgreSQL、ClickHouse、Redis 未重建。单节点部署，Redis 鉴权缓存 MAC 的 `CRYPTO_SECRET` 一致性问题不适用。
- 验证：`/api/status` 版本 `v1.0.0-rc.49-internal.20261109`；切换后日志里 `[ERR]` 只有已有的 `deepseek-v4-flash-0731` 无可用渠道。
- 回滚：`docker tag ghcr.io/flintylemming/new-api-enterprise:internal-custom-4466951 ghcr.io/flintylemming/new-api-enterprise:internal-custom`，再执行同一条 `up -d` 命令。新增的列旧版本会忽略；不要自动恢复数据库备份。

## 22. 2026-11-09 deepseek-flash / llm-prime 表达式加 `cc * 0`

- 原因：rc.49 起 Anthropic 语义下表达式没写 `cc` 时，缓存写入按输入价并入 `p`（见[总台账 rc.49 节](../README.md#2026-11-09-同步上游-v100-rc49)）。8850 上真正走表达式计费的 4 个模型都没写 `cc`；有流量的是 `deepseek-flash` 与 `llm-prime`（渠道 44，渠道 42 已禁用；`glm-5.3-flash` 只在 42 上，`deepseek-v4-flash-0731` 没有渠道）。切换前 7 天内这两个模型 Anthropic 语义请求的缓存写入共约 9.56 亿 tokens，按新规则约多收 1.24 亿额度（约 $247，相应用量的 +0.5% / +1.7%）。决定维持缓存写入免费。
- 改动：两个模型的四个档位都追加 `+ cc * 0`，其余不变：

  ```
  is_workday("Asia/Shanghai") && hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? (len <= 256000 ? tier("peak_standard", p * 3 + c * 3 + cc * 0) : tier("peak_long_context", p * 10 + c * 10 + cc * 0)) : (len <= 256000 ? tier("off_peak_standard", p * 0.2 + c * 0.2 + cc * 0) : tier("off_peak_long_context", p * 0.4 + c * 0.4 + cc * 0))
  ```

- 上线前验证：用 rc.49 计费代码计算 8850 一条真实用量（输入 63、缓存读 62464、缓存写 384，峰值档）：不加 `cc` 为 94667，加 `cc * 0` 为 94091，与 rc.44 现网相同；OpenAI 格式用量两者都是 7800。先在回滚事务里对生产库试跑，条件命中 1 行。
- 执行：备份 options 到 `options-before-cc0.sql` 后，06:45:23 UTC 单事务 `jsonb ||` 只改这两个 key（带「旧值等于 §20 表达式」条件），`/api/pricing` 06:45:54 前生效。
- 空档：06:44:55 容器启动到表达式生效约 1 分钟，期间 13 个 Anthropic 语义请求的 31.25 万缓存写入 tokens 按峰值输入价计费，上限约 $0.94（约 46.9 万额度），未退还。
- 验证：生效后的请求 `expr_b64` 含 `cc * 0`；抽查 3 条有缓存写入的 `deepseek-flash` 请求，`quota` 与「（输入 + 缓存读 + 输出）× 峰值价」完全一致（91814 / 99084 / 99633）。
- 回滚：用 `options-before-cc0.sql` 恢复两个表达式（恢复后 rc.49 会对缓存写入按输入价计费）。

## 23. 2026-11-12 渠道输出限速上线

- 改动：`feature/channel-output-pacing`（`93bbee5fd`，从 `38100f1f8` 切出）以 `--no-ff` 合入 `internal-custom`，合并提交 `5fe8ad1b7`。渠道设置新增 `output_tokens_per_second`（0 为不限速）与 `output_pacing_non_stream`，环境变量 `OUTPUT_PACING_MAX_BUFFER_MB` 默认 16。没有改表结构，只在渠道 `setting` JSON 里加了两个可选字段。
- 合并后验证：合并树与功能分支一致；`go build ./...`、`go vet`（`relay/helper`、`controller`、`model`）与这三个包的 `go test` 通过，`relaykit` 的 `GOWORK=off go build ./...` 通过，`web/` 的 `bun run build` 成功。
- 构建：`5fe8ad1b7` 打轻量 tag `v1.0.0-rc.49-internal.20261112` 推到 `enterprise`（此前未推的 `38100f1f8` 一并推上）。Docker run 43173912125（07:15–07:21 UTC）与 Release run 43173912118 都成功。`:v1.0.0-rc.49-internal.20261112`、`:internal-custom`、`:latest` 是同一个多架构清单 `sha256:3f74f53123096ccf1ef8e1739f5135e7c86c6cda5d439a469625a3c5a8a306bf`（本地 image `sha256:bf84da02f0e6…`，revision `5fe8ad1b7`）。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/pacing-20261112/`（目录 700、文件 600）：`compose.before.yaml`、`containers-before.txt`、`image-before.txt`。旧镜像本地另打 tag `:internal-custom-690f79f`（`sha256:9330f754d92f…`，revision `690f79f96`）。没有导出数据库，也没有彩排：`690f79f96..5fe8ad1b7` 在 `model/` 下只给 `ValidateSettings` 加了一条负数校验，迁移不变。
- 切换：compose 未改。`docker pull` 后 14:22:25–14:23:05 UTC 执行与 §21 相同的 `up -d --no-deps --wait --wait-timeout 180 new-api`，新容器 `9424e328f37a` healthy，重启 0 次；PostgreSQL、ClickHouse、Redis 未重建。
- 验证：`/api/status` 版本 `v1.0.0-rc.49-internal.20261112`；切换后渠道 44 的 `llm-prime` 流式与非流式请求正常完成并记消费日志。`[ERR]` 只有已有的 `deepseek-v4-flash-0731` 无可用渠道，和 1 条 `received=0` 的 client_gone 及其 `lastStreamData: []`（同类报错在切换前的 `oneapi-20261109144447.log` 里已有 169 条）。切换时所有渠道的限速都是 0，行为与旧版相同。
- 回滚：`docker tag ghcr.io/flintylemming/new-api-enterprise:internal-custom-690f79f ghcr.io/flintylemming/new-api-enterprise:internal-custom`，再执行同一条 `up -d`。旧版本会忽略渠道 `setting` 里的两个新字段。

## 24. 2026-11-12 慢速渠道 #45 与 `slow` 分组

- 目的：给算力紧张时需要限流的用户一个按输出速度限流、而不是按次数拒绝的去处。
- 改动（14:31 UTC 前后，单事务，SQL 存于 `backups/pacing-20261112/slow-channel.sql`）：
  - `GroupRatio` 加 `"slow": 1`，`UserUsableGroups` 加 `"slow": "慢速分组（输出限速 50 tokens/s）"`；两条 UPDATE 都带「旧值等于原 JSON」条件，各命中 1 行。按次数限流仍是全局关闭，`ModelRequestRateLimitGroup` 未改。
  - 照渠道 44 复制出渠道 45「[H200] DeepSeek V4.1 Flash Native Dual (Slow 50 tok/s)」：上游、key、模型（`llm-prime`、`deepseek-flash`）、模型映射、参数覆盖、高级自定义路由、优先级 91 都与 44 相同，分组只有 `slow`；`setting` 在 44 的基础上加 `output_tokens_per_second: 50`、`output_pacing_non_stream: true`。同时写入 `slow` × 两个模型的 2 条 abilities。渠道 44 未改。
- 生效：`/api/pricing` 的 `group_ratio` 与 `usable_group` 已包含 `slow`。
- 未做：还没有用 `slow` 分组的令牌发请求实测渠道 45 的限速；目前也没有用户或令牌在 `slow` 分组里，所以线上流量不受影响。
- 回滚：`backups/pacing-20261112/options-before-slow.sql` 恢复两个配置；在后台删除渠道 45（会一并删除它的 abilities）。

## 25. 2026-11-17 新用户默认订阅上线

- 改动：`feat/new-user-default-subscription`（从 `main` @ `48a6c87f9` 切出）以 `--no-ff` 合入 `internal-custom`，合并提交 `3ecec49fc`，台账提交 `0db351004`，详见 [patch 详情](feat-new-user-default-subscription.md)。新增 option `subscription_setting.new_user_plan_id`（默认 0，不发放），订阅管理页「设置」按钮配置；没有改表结构。
- 合并后验证：`go build ./...`、`go vet ./...`、`go test ./...`（52 个包）通过；新测试在本机临时容器的 SQLite 3.50.4、MySQL 8.4.5 / 5.7.44、PostgreSQL 15.17 / 9.6.24 上通过；`web/` 的 `bun run test`（219 个文件 / 2624 个用例）、`tsgo -b`、改动文件 `oxlint`、`i18n:sync` 通过。
- 构建：GitLab 上没有 CI 配置、本机也没有 GitLab 权限，仍走 GitHub Actions。`internal-custom` 快进推到 `enterprise`（`5fe8ad1b7..0db351004`），`0db351004` 打轻量 tag `v1.0.0-rc.49-internal.20261117` 推送。Docker run 44058832970（09:47:43–09:54:26 UTC）成功，Release run 44058832894 同时触发。`:v1.0.0-rc.49-internal.20261117` 与 `:internal-custom` 是同一个多架构清单 `sha256:ba809d6c6f9c2a0b27e7d3cae50820b58740d2d2bf3007e46fc5f67f5bac61d0`（本地 image `sha256:0df66e33a76a…`，revision `0db351004`）。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/newuser-sub-20261117/`（目录 700、文件 600）：`compose.before.yaml`、`containers-before.txt`、`image-before.txt`。旧镜像本地另打 tag `:internal-custom-5fe8ad1`（`sha256:bf84da02f0e6…`，revision `5fe8ad1b7`）。没有导出数据库，也没有彩排：`5fe8ad1b7..0db351004` 在 `model/` 下只加了发放函数和常量，迁移不变。
- 切换：compose 未改。`docker pull` 后 09:55:15–09:56:00 UTC 执行与 §21 相同的 `up -d --no-deps --wait --wait-timeout 180 new-api`，新容器 `1311413bb6c2` healthy，重启 0 次；PostgreSQL、ClickHouse、Redis 未重建。
- 验证：`/api/status` 版本 `v1.0.0-rc.49-internal.20261117`；未登录访问 `GET /api/subscription/admin/settings` 返回 401（路由已注册）；`options` 表暂无 `subscription_setting.new_user_plan_id`，即未开启自动发放，行为与旧版相同。切换后日志里 75 个 relay 请求 200，唯一的 503 / `[ERR]` 是已有的 `deepseek-v4-flash-0731` 无可用渠道。
- 待办：在「订阅管理 → 设置」里选择「5小时150M套餐」（plan 2）后才开始自动发放；588 号用户在功能上线前创建，需要手动补发。
- 回滚：`docker tag ghcr.io/flintylemming/new-api-enterprise:internal-custom-5fe8ad1 ghcr.io/flintylemming/new-api-enterprise:internal-custom`，再执行同一条 `up -d`。旧版本会忽略 `subscription_setting.new_user_plan_id`；已经以 `new_user` 来源发放的订阅照常生效。

## 26. 2026-12-01 embedding 响应补 `model` 修复上线

- 背景：Dify 1.7.1 在「OpenAI-API-compatible」里添加 `qwen3-embedding`（Endpoint 指向 8850）时凭据校验报 `Credentials validation failed: invalid response`。上游 embedding 服务不返回顶层 `model`，网关原样透传，而该 Dify 版本同期的插件（< 0.0.50）要求响应里有 `model`。当时 8850 响应头 `x-new-api-version` 为 `v1.0.0-rc.52-internal.20261128`；该版本的构建与上线本台账没有单独一节。
- 改动：`fix/embedding-response-model`（从 `v1.0.0-rc.52` @ `04dfcbb71` 切出；本地 `main` 与 `enterprise/main` 仍停在 rc.49 `48a6c87f9`）以 `--no-ff` 合入 `internal-custom`，合并提交 `7c99f406c`，台账提交 `444c0348d`，详见 [patch 详情](fix-embedding-response-model.md)。本次不同步上游，基线仍为 rc.52。`75a3ad307..444c0348d` 只改了 `relay/` 两个文件和文档，没有表结构、设置或计费变化。
- 合并后验证：`go build ./...`、`go vet ./relay/ ./relay/channel/openai/`、`go test ./relay/...` 通过；新测试 `TestEmbeddingResponseBackfillsMissingModel` 的 missing / null 两个用例在修复前失败、修复后通过。
- 构建：`internal-custom` 快进推到 `enterprise`（`75a3ad307..444c0348d`），`444c0348d` 打轻量 tag `v1.0.0-rc.52-internal.20261201` 推送。Docker run 46620866425（09:52:25–09:59:20 UTC）成功，Release run 46620866220 同时触发，10:08:24 UTC 成功。`:v1.0.0-rc.52-internal.20261201`、`:internal-custom`、`:latest` 是同一个多架构清单 `sha256:4f9acf8eebbe41d616fb647c27bffd17b4c2e1c820ee95859c087296c7c8affe`（label revision `444c0348d`，version `v1.0.0-rc.52-internal.20261201`）。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/embedding-model-20261201/`（目录 700、文件 600）：`compose.before.yaml`、`containers-before.txt`、`image-before.txt`。旧镜像本地另打 tag `:internal-custom-75a3ad3`（`sha256:1cf35189cdc3…`，revision `75a3ad307`，version `v1.0.0-rc.52-internal.20261128`）。没有导出数据库，也没有彩排：迁移不变。
- 切换：compose 未改。`docker pull` 后新镜像本地 image `sha256:0a0e71b64ee5…`（revision `444c0348d`）；10:09:05–10:10:06 UTC 执行与 §21 相同的 `docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`，新容器 `983d1484ed1f` healthy，重启 0 次；PostgreSQL、ClickHouse、Redis 未重建。
- 验证：`/api/status` 返回 `success: true`、版本 `v1.0.0-rc.52-internal.20261201`。切换后约 1 分钟内 34 个请求 200；`[ERR]` 只有已有的三类：`user 0` 的 `Invalid token`（上一份日志 `oneapi-20261128140507.log` 里已有 2635 条）、`deepseek-v4-flash-0731` 与 `qwen3.8-27b` 未配置分组。切换后还没有 embedding 请求，修复本身待 Dify 重新保存 `qwen3-embedding` 凭据时确认。
- 回滚：`docker tag ghcr.io/flintylemming/new-api-enterprise:internal-custom-75a3ad3 ghcr.io/flintylemming/new-api-enterprise:internal-custom`，再执行同一条 `up -d`。

## 27. 2026-12-03 同步任务日志用时与首字上线

- 背景：TypeSafe 插件（`jev-*`，`POST /v1/systemone`）在提交响应里就带回结果，任务消费日志却不写时间：`use_time` 为 0，没有 `duration_ms` 和 `frt`，日志页只显示"用时 0.0s"。切换前 ClickHouse 里当天（Asia/Shanghai）已有 4323 条 `jev-latest` 消费日志，最新 3 条都是 `task_sync: true`、`use_time` 0，没有 `duration_ms` / `frt`。
- 改动：`fix/sync-task-log-timing`（从 `internal-custom` @ `68162d3d4` 切出，依赖 `fix/log-duration-ms` 的 `UseTimeMillis`）以 `--no-ff` 合入 `internal-custom`，功能提交 `b440e4ed7`，合并提交 `aa7a2bda9`，台账提交 `fb0dd4009`；记为 `fix/log-duration-ms` 的扩展，详见 [patch 详情](fix-log-duration-ms.md#2026-12-03-扩展提交时即完成的任务记录用时与首字)。`68162d3d4..fb0dd4009` 只改了 `relay/relay_task.go`、`service/task_billing.go`、`web/` 的日志时间显示、测试和文档，没有表结构、设置或计费变化。
- 合并后验证：合并树与功能分支一致（`git diff` 为空）；`go build ./...`、`go vet ./service/ ./relay/`、`go test ./...`（55 个包）通过；`web/` 的 `bun run test`（254 个文件 / 3058 个用例）、`tsgo -b`、改动文件 `oxlint` 通过。用真实 TypeSafe 1.2.0 插件走控制器全链路（模拟上游延迟 300ms）：消费日志 `frt` 302、`duration_ms` 310、`task_sync` true。
- 构建：`internal-custom` 快进推到 `enterprise`（`68162d3d4..fb0dd4009`），`fb0dd4009` 打轻量 tag `v1.0.0-rc.52-internal.20261203` 推送。Docker run 47053437389（06:52:52–07:01:01 UTC）成功，Release run 47053437433 同时触发，06:59:40 UTC 成功。`:v1.0.0-rc.52-internal.20261203`、`:internal-custom`、`:latest` 是同一个多架构清单 `sha256:21fb6d1f05a12c7b2cb05c72cff46db74ec4c171b69e21c396ebd8da3a9697c4`（label revision `fb0dd4009`，version `v1.0.0-rc.52-internal.20261203`）。
- 切换前状态：8850 实际运行的是 12-01 重新构建的 `v1.0.0-rc.52-internal.20261201`（revision `68162d3d4`，本地 image `sha256:47baa454a0ae…`，容器 `e9145b1f06d4`，2026-12-01 10:30:31 UTC 启动），不是 §26 记的 revision `444c0348d` / 容器 `983d1484ed1f`。那次 tag 改指 `68162d3d4` 后的重建与重新上线，本台账没有单独记录。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/sync-task-timing-20261203/`（目录 700、文件 600）：`compose.before.yaml`、`containers-before.txt`、`image-before.txt`。旧镜像本地另打 tag `:internal-custom-68162d3`（`sha256:47baa454a0ae…`）。没有导出数据库，也没有彩排：迁移不变。
- 切换：compose 未改。`docker pull` 后新镜像本地 image `sha256:4feec4ab4f89…`（revision `fb0dd4009`）；07:07:17–07:08:02 UTC 执行与 §21 相同的 `docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`，新容器 `855b8941c008` healthy，重启 0 次；PostgreSQL、ClickHouse、Redis 容器 ID 不变，未重建。
- 验证：`/api/status` 返回 `success: true`、版本 `v1.0.0-rc.52-internal.20261203`。切换后约 1 分钟内（`oneapi-20261203150731.log`）38 个请求 200。1 个 401 和 `[ERR]` 里唯一的 `Invalid token` 是已有类别（上一份日志 `oneapi-20261201183032.log` 有 2422 条）；2 个 404 是 `/v1/chat/completions` 与 `/v1/messages/count_tokens`，上一份日志里分别已有 5371 条和 817 条。切换后还没有 `jev` 请求（当天最后一条在 12:38 CST），线上日志里的 `frt` / `duration_ms` 待下一批 TypeSafe 请求确认。
- 回滚：`docker tag ghcr.io/flintylemming/new-api-enterprise:internal-custom-68162d3 ghcr.io/flintylemming/new-api-enterprise:internal-custom`，再执行同一条 `up -d`。旧版本不写这两个字段，已经写入的日志不受影响。

## 28. 2026-12-03 同步任务日志 Token 列上线

- 背景：§27 上线后 TypeSafe（`jev-*`）同步任务日志已带 `frt` / `duration_ms`（16:07 CST `cto_service` 那批 29 条都有，§27 待确认项已确认）。但这些日志的 `prompt_tokens` / `completion_tokens` 仍为 0：日志页 Token 列显示"-"，费用列显示的是额度（`jev-latest` 表达式 `u("input_tokens") * 0.2 / 1000000`，额度约为 token 数的 1/10），实际 token 数只在详情"Billing parameters: input_tokens: N"里。这被误读成一个请求被拆成了很多几十、几百 token 的小请求；实际是客户端每条消息单独调一次 `/v1/systemone`（上游 kev 日志同一时段也是 29 个 POST）。
- 改动：`fix/sync-task-log-tokens`（从 `internal-custom` @ `ce115ba0b` 切出，改动挨着 §27 的计时分支）以 `--no-ff` 合入 `internal-custom`，功能提交 `96c9f7aaf`，合并提交 `b9da8f370`。`LogTaskConsumption` 对提交时已 `SUCCESS` 的任务，把结算后的 `input_tokens` / `output_tokens` 用量事实（插件声明的 number 字段，宿主已按 int32 饱和）经 `common.QuotaRound` 写进 `prompt_tokens` / `completion_tokens`。即时失败（`finalQuota` 为 0，事实仍是预扣值）和异步任务（提交时用量未知）仍记 0。额度、预扣和结算不变；顺带影响：开了 `DataExportEnabled` 时 `quota_data.token_used`、请求插件 `report` 记录的 `usage.promptTokens` / `completionTokens` 也计入这些 token。AGENTS.md 不允许未经要求在 `docs/` 下新增文件，所以没有独立 `patches/` 文档，详情记在本节。
- 测试：`service/task_billing_test.go` 已有表测 `TestLogTaskConsumptionMarksInlineResultsAndDiscardedArtifacts` 加 `wantTokens` 列，每行快照带 `input_tokens: 730`、`output_tokens: 12`：只有即时成功一行记 730 / 12，异步、OpenAI 图片等待、即时失败三行为 0。该表是上游测试，上游改表行时要补这一列。
- 合并后验证：合并树与功能分支一致（`git diff` 为空）；`gofmt -l service/` 为空，`go build ./...`、`go vet ./service/`、`go test ./...`（55 个包）通过。`web/` 未改：Token 列只要 `prompt_tokens` 或 `completion_tokens` 非 0 就显示，不区分任务日志。没有表结构变化。
- 冲突风险：`service/task_billing.go` 的 `LogTaskConsumption` 上游常改，合并时确认 token 仍只在提交时 `SUCCESS` 且有 `TieredBillingSnapshot` 时从 `UsageFacts` 读取，并传给 `RecordConsumeLogParams`。
- 构建：`internal-custom` 快进推到 `enterprise`（`ce115ba0b..93f57666f`），`93f57666f` 打轻量 tag `v1.0.0-rc.52-internal.20261203.2` 推送（当天已有 `v1.0.0-rc.52-internal.20261203`，加 `.2` 后缀）。Docker run 47073249167（09:09:34–09:16:33 UTC）成功，Release run 47073249446 同时触发，09:16:21 UTC 成功。`:v1.0.0-rc.52-internal.20261203.2` 与 `:internal-custom` 是同一个多架构清单 `sha256:290da48fe7c8df04ce97c68e6d7a817a357c0b37e39ebb1b9128809fb000d711`（label revision `93f57666f`，version `v1.0.0-rc.52-internal.20261203.2`）。
- 切换前状态：8850 运行 §27 的 `v1.0.0-rc.52-internal.20261203`（revision `fb0dd4009`，本地 image `sha256:4feec4ab4f89…`，容器 `855b8941c008`，07:07:31 UTC 启动）。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/sync-task-log-tokens-20261203/`（目录 700、文件 600）：`compose.before.yaml`、`containers-before.txt`、`image-before.txt`。旧镜像本地另打 tag `:internal-custom-fb0dd40`（`sha256:4feec4ab4f89…`）。没有导出数据库，也没有彩排：迁移不变。
- 切换：compose 未改。`docker pull` 后新镜像本地 image `sha256:6461a1d95926…`（revision `93f57666f`）；09:17:55–09:18:40 UTC 执行与 §21 相同的 `docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`，新容器 `b4ac25a9e341` healthy，重启 0 次；PostgreSQL、ClickHouse、Redis 容器 ID 不变，未重建。
- 验证：`/api/status` 返回 `success: true`、版本 `v1.0.0-rc.52-internal.20261203.2`。切换后约 1 分钟内（`oneapi-20261203171809.log`）51 个请求 200。2 个 401 与 `[ERR]` 里的 `Invalid token`、`deepseek-v4-flash-0731` / `qwen3.8-27b` 未配置分组都是已有类别；2 个 404 都是 `POST /v1/chat/completions`（§27 已记为已有类别）；1 条 `client_gone`、`received=0`，上一份日志 `oneapi-20261203150731.log` 里有 4 条。切换后 20 分钟内（至约 09:38 UTC）没有 `jev` 请求，于是在 09:59:12 UTC 用 root 令牌（id 697）发了一条 `jev-latest` 测试请求（`/tmp/req_jev-latest.json`，3 个问题）：HTTP 200，0.13s，上游 `usage` 为 `input_tokens` 101 / `output_tokens` 182。新日志 `prompt_tokens` 101，等于 `other.usage_facts.input_tokens`；额度 10，`duration_ms` 45，`frt` 35，`task_sync` true。`completion_tokens` 为 0：TypeSafe 插件的 `extractUsageOnComplete` 只上报 `input_tokens`（输出免费，不作为用量事实），这是预期行为。
- 回滚：`docker tag ghcr.io/flintylemming/new-api-enterprise:internal-custom-fb0dd40 ghcr.io/flintylemming/new-api-enterprise:internal-custom`，再执行同一条 `up -d`。旧版本不写这两列，已经写入的日志不受影响。

## 29. 2026-12-10 渠道 #43 / #44 / #45 开启 `/v1/responses`

- 背景：三个渠道都是高级自定义（type 58），原来只有 `/v1/messages`、`/v1/chat/completions` 两条原生路由，`/v1/responses` 请求选中它们后没有可匹配的路由。上游都是 vLLM（10.0.24.20:30000 为 0.34.1rc1.dev438，Inkling-2-Mini；10.0.24.40:30000 为 0.34.0，DeepSeek-V4.1-Flash-1017），直连 `/v1/responses` 实测非流式、流式都正常，返回 `usage`（含 `input_tokens_details.cached_tokens`），所以用原生转发，不用 `openai_responses_to_openai_chat_completions` 转换。
- 改动（06:01 UTC 前后，单事务，SQL 存于 `backups/responses-route-20261210/add-responses-route.sql`）：三个渠道的 `settings.advanced_custom.advanced_routes` 末尾各加一条 `{"incoming_path":"/v1/responses","upstream_path":"/v1/responses","converter":"none"}`，`UPDATE` 带「`type = 58` 且尚无 `/v1/responses` 路由」条件，命中 3 行。其余字段（`setting`、模型映射、参数覆盖、分组、优先级）未改；参数覆盖的 `thinking.type` 规则在 Responses 请求体里没有 `thinking` 时不触发。没有重启容器，靠 `SYNC_FREQUENCY`（默认 60s）的渠道缓存同步生效。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/responses-route-20261210/`（目录 700、文件 600）：`channels-43-45-before.sql`（三行 `--column-inserts`）、`settings-before.txt`。
- 验证：用 root 令牌（id 697，default 组）经 8850 发 `/v1/responses`。`inkling-2-mini` 走渠道 43、`llm-prime` 走渠道 44，非流式与流式都 HTTP 200、`status` completed，流式事件完整（`response.created` … `response.completed`）。消费日志 `other.request_path` 为 `/v1/responses`，`prompt_tokens` / `completion_tokens` 与上游 `usage` 一致；`llm-prime` 在工作日峰时表达式下 34/98 记额度 198、33/46 记 119，即每 token 1.5，与 chat 路径同一表达式。响应里的 `model` 是上游名（如 `DeepSeek-V4.1-Flash-1017`），原生转发不改写。
- 未做：渠道 45 没有端到端实测。它只在 `slow` 组，唯一的 `slow` 令牌 772 属于用户 269（ponyx），没有借用；管理端渠道测试接口需要新版个人访问令牌（旧 `access_token` 返回 `ACCESS_TOKEN_LEGACY_RETIRED`），也没有为此新建。45 的路由 JSON 与 44 相同；输出限速对 `RelayFormatOpenAIResponses` 生效（`controller/relay.go` 的 `StartOutputPacing`），按 Responses 字符串 `delta` 计 token。过去 7 天渠道 45 没有任何请求。
- 回滚：对三个渠道执行 `UPDATE channels SET settings = jsonb_set(settings::jsonb, '{advanced_custom,advanced_routes}', (SELECT jsonb_agg(r) FROM jsonb_array_elements(settings::jsonb->'advanced_custom'->'advanced_routes') r WHERE r->>'incoming_path' <> '/v1/responses'))::text WHERE id IN (43,44,45);`，或按 `settings-before.txt` 写回原值，等下一次渠道同步。

## 30. 2026-12-20 拆分关键接口限流桶与前端 429 修复上线

- 背景：内网多客户端共用 NAT 出口 IP，高频 `GET /api/usage/token/` 额度轮询与前端静默 `POST /api/user/auth/refresh` 此前与 `POST /api/user/login` 等高敏认证路由共用 20 次/1200s 的 `CriticalRateLimit`（Redis 键 `rateLimit:v2:ip:CT:<ip>`），正常使用即可耗尽整个出口 IP 的 `CT` 配额，导致同 IP 登录与续期全部被拒（空响应体 HTTP 429）。同时前端对空响应体/反代 HTML 429 未做映射，直接展示裸 Axios 文案 `Request failed with status code 429`；一次页面加载还会触发最多 4 次级联 `/api/user/auth/refresh` 请求，TanStack Query 也会对 429 自动重试（最多 5 次尝试）。
- 改动：`fix/split-critical-rate-limit`（从 `internal-custom` @ `b6204a617` 切出）以 `--no-ff` 合入 `internal-custom`，功能提交 `bb4503681`，合并提交 `e9be81fa8`。本次不同步上游，无表结构或计费变化。AGENTS.md 不允许未经要求在 `docs/` 下新增文件，故无独立 `patches/` 文档，详情记在本节：
  - 后端（7 个文件：`common/constants.go`、`common/init.go`、`middleware/rate-limit.go`、`router/api-router.go`、`service/auth_session.go` 及 2 个测试文件）：新增 `AuthRefreshRateLimit()`（mark `AR`，键 `rateLimit:v2:ip:AR:<ip>`，环境变量 `AUTH_REFRESH_RATE_LIMIT_ENABLE=true`、`AUTH_REFRESH_RATE_LIMIT=300`、`AUTH_REFRESH_RATE_LIMIT_DURATION=600`）挂在 `POST /api/user/auth/refresh`（保留 `SessionCookieOriginGuard()` 与 `DisableCache()`）；新增 `TokenUsageRateLimit()`（mark `TU`，键 `rateLimit:v2:ip:TU:<ip>`，环境变量 `TOKEN_USAGE_RATE_LIMIT_ENABLE=true`、`TOKEN_USAGE_RATE_LIMIT=300`、`TOKEN_USAGE_RATE_LIMIT_DURATION=600`）挂在 `/api/usage` 路由组（`GET /api/usage/token/`，保留 `CORS()` 与 `TokenAuthReadOnly()`）。`POST /api/user/login`、`POST /api/user/auth/logout`、2FA/Passkey/OAuth/注册/重置/验证与 `GET /api/log/token` 全部留在 `CriticalRateLimit()`（`CT`，20/1200s）。`writeRateLimited` 保持不变（HTTP 429 + `Retry-After` + 空响应体），Redis 故障继续 fail-closed 返回 500。
  - 前端（`web/` 下 8 个文件）：`server-error-message.ts` 与 `secure-verification.ts`（`AuthOperationError.from`）将空响应体/反代 HTML 429 映射为已有 i18n key `Too many requests`（7 种语言均已翻译，未改语言文件），同时保留 `AUTH_SESSION_ISSUANCE_LIMIT`、`message_key` 等结构化 429 文案；`auth-session.ts` 解析 RFC 9110 `Retry-After`（秒数与 HTTP-date，兼容 `AxiosHeaders` 与普通对象，限幅 `[1s, 30s]`、默认 `10s`），冷却期内短路 `refreshAuthentication()`（跳过网络与 `navigator.locks`、将 `bootstrapState` 复位为 `'idle'`），429 不清有效内存会话与 HttpOnly refresh cookie，`applyAuthBundle()` / `clearAuthentication()` 立即清冷却；`routes/_authenticated/route.tsx` 在 429 时保持严格 fail-closed（重定向 `/sign-in` 并经 WeakSet 去重弹出单次提示）；`query-client.ts` 将 `429` 移出自动重试列表。
- OWASP ASVS v5.0.0 合规说明：对照 **OWASP ASVS v5.0.0** 及 OWASP Authentication / Session Management Cheat Sheets 核对并验证以下控制项，无未满足项：`V6.1.1` / `V6.3.1`（所有登录/凭据/2FA/Passkey/OAuth/注册/重置/验证接口保持 `CT` 20/1200s 防暴力破解，拆桶消除合法流量自拒绝服务）；`V2.4.1`（`AR`/`TU` 仍强制 IP 限流防资源耗尽）；`V7.2.1` / `V7.4.1` / `V7.4.2` / `V10.4.5`（服务端会话校验、`SessionCookieOriginGuard`、`DisableCache`、会话撤销与 refresh token 轮换未弱化）；`V16.5.1`（统一用户安全本地化报错，响应与日志不泄露密钥/令牌/Cookie）；`V16.5.2`（后端发 `Retry-After`、前端遵守退避并停止刷新与查询重试风暴）；`V16.5.3`（后端 Redis 故障 fail-closed 返回 500，前端 `_authenticated` 守卫 429 fail-closed 跳转 `/sign-in` 不放行未鉴权视图）。
- 测试：仅扩展已有测试文件，未新增测试文件：`middleware/rate_limit_test.go` 新增 `TestAuthRefreshAndTokenUsageRateLimitsUseIndependentBuckets`（覆盖默认常量、`TU`/`AR`/`CT` 互不干扰、`Retry-After`、开关、Redis 异常 fail-closed 500 与内存限流器隔离）；`router/access_token_scope_test.go` 新增 `TestApiRouterIsolatesAuthRefreshAndTokenUsageFromCriticalRateLimit`（`SetApiRouter` + `miniredis` 验证路由挂载顺序、`TokenAuthReadOnly`、`SessionCookieOriginGuard`、`DisableCache` 及 `TU`+`AR` 打满后 `POST /api/user/login` 仍受独立 `CT` 保护）；`web/src/lib/server-error-message.test.ts`、`web/src/lib/__tests__/server-error-notifications.test.ts`、`web/src/lib/auth-session.test.ts` 覆盖 429 本地化、结构化文案保留、`AuthOperationError.from`、生产模式 Query 不重试 429、`Retry-After` 解析/限幅、4 次级联仅发 1 次刷新请求、冷却复位与 `_authenticated` fail-closed 守卫。
- 合并后验证：合并树与功能分支一致（`git diff fix/split-critical-rate-limit` 为空）；`gofmt -l common/ middleware/ router/ service/` 为空，`go build ./...`、`go vet ./common ./middleware ./router ./service`、`go test ./...`（55 个有测试的包全部通过）及新增限流隔离用例 `go test -count=2 -race` 通过；`web/` 下 `bun run test src/lib/server-error-message.test.ts src/lib/__tests__/server-error-notifications.test.ts src/lib/auth-session.test.ts`（3 个文件 / 52 个用例）、`./node_modules/.bin/tsgo -b --noEmit`、改动 8 文件 `oxlint` / `oxfmt --check` 与 `bun run build`（Rsbuild，68.1 MB / gzip 20.9 MB）均通过。没有数据库表结构或迁移变更。
- 冲突风险：`common/constants.go`、`common/init.go`、`middleware/rate-limit.go`、`router/api-router.go`、`web/src/lib/auth-session.ts`、`web/src/routes/_authenticated/route.tsx` 属于上游高频改动文件。后续同步上游时需核对：① `POST /api/user/auth/refresh` 保持 `SessionCookieOriginGuard -> AuthRefreshRateLimit -> DisableCache` 顺序；② `GET /api/usage/token/` 保持 `CORS -> TokenUsageRateLimit -> TokenAuthReadOnly`；③ 所有登录/凭据/验证路由仍在 `CriticalRateLimit`；④ 前端保留 429 本地化、refresh `Retry-After` 冷却、`_authenticated` fail-closed 与 Query 跳过 429 重试。
- 构建：`internal-custom` 快进推到 `enterprise`（`832f289d7..7836bd635`，含 §29 补录提交 `b6204a617`、合并提交 `e9be81fa8` 与 §30 预打标提交 `7836bd635`），`7836bd635` 打轻量 tag `v1.0.0-rc.52-internal.20261220` 推送。Docker run 50595030248（07:11:21–07:17:52 UTC）成功，Release run 50595030225（07:11:21–07:16:53 UTC）同时触发并成功。`:v1.0.0-rc.52-internal.20261220` 与 `:internal-custom` 是同一个多架构清单 `sha256:d104b9126d187b5c6730a21a72327eb2087c450f5f859341eab68400ab02cbf6`（label revision `7836bd635ecbf9510c92b618d68359f96f7f63f9`，version `v1.0.0-rc.52-internal.20261220`）。
- 切换前状态：8850 运行 §28 的 `v1.0.0-rc.52-internal.20261203.2`（revision `93f57666f`，本地 image `sha256:6461a1d95926…`，容器 `b4ac25a9e341`，2026-12-03 09:18:09 UTC 启动，重启 0 次）。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/split-rate-limit-20261220/`（目录 700、文件 600）：`compose.before.yaml`、`containers-before.txt`、`image-before.txt`。旧镜像本地另打 tag `:internal-custom-93f5766`（`sha256:6461a1d95926…`）。没有导出数据库，也没有彩排：无数据库表结构或迁移变更。
- 切换：compose 未改。`docker pull` 后新镜像本地 image `sha256:23c276566e6d…`（revision `7836bd635`）；07:18:48–07:19:34 UTC 执行与 §21 相同的 `docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`，新容器 `52776b04428b` healthy，重启 0 次；PostgreSQL（`2f1fb5901cc0`）、ClickHouse（`01f3dab01923`）、Redis（`1c8098576cc9`）容器 ID 不变，未重建。
- 验证：`/api/status` 返回 `success: true`、版本 `v1.0.0-rc.52-internal.20261220`。切换后约 1 分钟内（`oneapi-20261220151904.log`）24 个请求 200，0 条 `[FATAL]`；`[ERR]` 与非 200 仅包含已有类别（2 个 404 为 `POST /v1/chat/completions` 的 `deepseek-v4-flash-0731` / `qwen3.8-27b` 未配置分组，1 个 401 为 `user 0` 的 `Invalid token`，另加 1 条本机探活 401）。Redis 实测验证分桶生效：线上 NAT 客户端 `172.16.49.6` 的 `GET /api/usage/token/`（HTTP 200）写入独立桶 `rateLimit:v2:ip:TU:172.16.49.6`（`val=1`、`ttl=557s <= 600s`），切换前遗留的 `rateLimit:v2:ip:CT:172.16.49.6`（`val=8`）未被累加；本机无 Cookie 探测 `POST /api/user/auth/refresh`（带同源 `Origin`）返回 401 且带 `Cache-Control: no-store`、`X-New-Api-Version: v1.0.0-rc.52-internal.20261220`，写入独立桶 `rateLimit:v2:ip:AR:10.16.32.1`（`val=1`、`ttl=600s`），不触碰 `CT`。
- 回滚：`docker tag ghcr.io/flintylemming/new-api-enterprise:internal-custom-93f5766 ghcr.io/flintylemming/new-api-enterprise:internal-custom`，再执行 `docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`。旧版本不读写 `AR` / `TU` 键，已有 Redis 键最多 600 秒自然过期。

## 31. 2026-12-20 v1.0.0-rc.53 同步镜像构建与上线

- 源码：上游 `v1.0.0-rc.53`（`014325359`）以 `--no-ff` 合入 `internal-custom`，合并提交 `d95c1f719`，同步、核对与六引擎数据库矩阵记录提交 `397c777d4`，详见[总台账 rc.53 同步记录](../README.md#2026-12-20-同步上游-v100-rc53)。合并后六引擎数据库矩阵、后端/前端测试与构建已在提交前通过，本次无新增表或列迁移。
- 构建：`main`（`48a6c87f9..014325359`）与 `internal-custom`（`1571f2e9f..397c777d4`）快进推到 `enterprise`，`397c777d4` 打轻量 tag `v1.0.0-rc.53-internal.20261220` 推送。Docker run [50607282023](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/50607282023)（09:24:37–09:32:01 UTC）成功，Release run [50607282019](https://github.com/FlintyLemming/new-api-enterprise/actions/runs/50607282019)（09:24:37–09:31:08 UTC）同时触发并成功。`:v1.0.0-rc.53-internal.20261220`、`:internal-custom` 与 `:latest` 是同一个多架构清单 `sha256:f404119fb4d69e734df525add386edc41158d563717d220093c326b5b0c57b51`（amd64 `sha256:367c0e9c5a9301041ee200e671ae9d76016de1eef25fbe4d5f366493d446f0f6`，arm64 `sha256:4a35b25648931ca5028a79000abcffbdeb5d3bcfbfbf37a621c194422898b097`；label revision `397c777d478c6b8a71191113ebe945c97d75bf85`，version `v1.0.0-rc.53-internal.20261220`）。
- 切换前状态：8850 运行 §30 的 `v1.0.0-rc.52-internal.20261220`（revision `7836bd635`，本地 image `sha256:23c276566e6d…`，容器 `52776b04428b`，2026-12-20 07:19:03 UTC 启动，重启 0 次）。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/rc53-20261220/`（目录 700、文件 600）：`compose.before.yaml`、`containers-before.txt`、`image-before.txt`、PostgreSQL 完整逻辑备份 `postgres-before.dump`（537213865 字节，`pg_restore --list` 1134 项）与 `schema-before.sql`（262288 字节）。旧镜像本地另打 tag `:internal-custom-7836bd6`（`sha256:23c276566e6d…`，revision `7836bd635`）。ClickHouse 未导出：rc.53 无日志库表结构变更。
- 切换：compose 未改。`docker pull ghcr.io/flintylemming/new-api-enterprise:internal-custom` 后确认本地 image `sha256:e5ce5641f030…`（revision `397c777d478c6b8a71191113ebe945c97d75bf85`，version `v1.0.0-rc.53-internal.20261220`）；09:36:57–09:37:37 UTC 执行与 §21 相同的 `docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`，新容器 `2e341b9e5d0b` 于 09:37:06 UTC 启动，主库迁移约 3 秒就绪，healthy，重启 0 次；PostgreSQL（`2f1fb5901cc0`）、ClickHouse（`01f3dab01923`）、Redis（`1c8098576cc9`）容器 ID 不变，未重建。
- 验证：`/api/status` 返回 HTTP 200、响应头 `X-New-Api-Version: v1.0.0-rc.53-internal.20261220`、JSON `success: true` 与 `version: "v1.0.0-rc.53-internal.20261220"`；首页 `GET /` HTTP 200。生产库 `--schema-only` 与 `schema-before.sql` 对比一致（无表结构变更）。切换后约 2.5 分钟内（`oneapi-20261220173706.log`，截至 09:39:32 UTC）127 个请求 HTTP 200（含线上 `POST /v1/chat/completions`、`/api/status`、`/api/pricing`、`/api/usage/token/`、`/v1/models` 与首页），0 条 `[FATAL]`；6 个 404 与 6 条 `[ERR]` 全部为已有类别（`user 422` 的 `deepseek-v4-flash-0731` ×3 与 `qwen3.8-27b` ×3 未配置分组）。
- 回滚：`docker tag ghcr.io/flintylemming/new-api-enterprise:internal-custom-7836bd6 ghcr.io/flintylemming/new-api-enterprise:internal-custom && docker compose -f /home/flintylemming/appdata/8850-new-api/compose.yaml up -d --no-deps --wait --wait-timeout 180 new-api`。本次无数据库 schema 变更；不要自动恢复数据库备份。

## 32. 2026-12-21 DeepSeek 活跃模型长上下文计费阈值由 256k 放宽至 500k

- 背景与范围：将 8850 `new-api` 上渠道 #44 / #45 当前活跃的 4 个 DeepSeek 映射模型（均映射至上游 vLLM `DeepSeek-V4.1-Flash-1214`）的长上下文阶梯阈值由 `256000` 放宽至 `500000` tokens，其余规则（`Asia/Shanghai` 工作日 09:00–18:00 峰时 / 其余谷时、峰 3 / 10、谷 0.2 / 0.4、`cc * 0` 缓存写入免费）不变。仅修改 PostgreSQL `options` 表的 `billing_setting.billing_expr` 中 4 个活跃键：`llm-prime`、`deepseek-flash`、`deepseek-v4.1-flash-1214`、`llm-prime-256k`。其余 9 个键全部保持原样，包括已停用但仍保留 `len <= 256000` 的 `deepseek-v4-flash-0731`、`glm-5.3-flash`，以及 `gpt-6-astra`、`gpt-image-2`、`gpt-image-2.5-flare`、`gpt-image-2.5-sunburst`、`jev-latest`、`kev-latest`、`qwen-image-2.1`；`billing_setting.billing_mode`、旧倍率表、渠道配置与代码/镜像均未改动，未重启任何容器（`new-api` 仍为 §31 启动的 `2e341b9e5d0b`，启动于 `2026-12-20T09:37:06Z`，重启 0 次，healthy）。变更前已确认原 7810 `model-dynamic-control` 已下线归档，无自动化进程写入 `options`。
- 改动：上述 4 个模型的表达式由 `sha256[:12]=d1228c4ea08d`（两处 `len <= 256000`）统一更新为 `sha256[:12]=c605800dfb45`（仅将两处 `len <= 256000` 替换为 `len <= 500000`）：

  ```
  is_workday("Asia/Shanghai") && hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? (len <= 500000 ? tier("peak_standard", p * 3 + c * 3 + cc * 0) : tier("peak_long_context", p * 10 + c * 10 + cc * 0)) : (len <= 500000 ? tier("off_peak_standard", p * 0.2 + c * 0.2 + cc * 0) : tier("off_peak_long_context", p * 0.4 + c * 0.4 + cc * 0))
  ```

- 上线前验证与彩排：
  - Go 计费引擎预检：通过 `billing_setting.SmokeTestExpr`、`billingexpr.CompileFromCache`、`billingexpr.UsedVars` 与 `service.BuildTieredTokenParams`（同时覆盖 OpenAI 包含缓存与 Anthropic 不含缓存语义，`c=1000`、`cc=5000` 验证 `cc * 0` 不计费），在峰时（工作日 10:00 CST）与谷时（工作日 20:00 CST 及周日 10:00 CST）核对 `len = 256000 / 256001 / 500000 / 500001` 全部 12 组边界均通过：峰时 `256000 -> peak_standard (quota 378000)`、`256001 -> peak_standard (378002)`、`500000 -> peak_standard (744000)`、`500001 -> peak_long_context (2480005)`；谷时 `256000 -> off_peak_standard (25200)`、`256001 -> off_peak_standard (25200)`、`500000 -> off_peak_standard (49600)`、`500001 -> off_peak_long_context (99200)`；实时 `billingexpr.ComputeTieredQuota`（2026-12-21 19:01 CST 谷时）结果一致。
  - 前端求值器与可视化编辑器预检（`web/src/features/pricing/lib/billing-expression/`）：编译通过，可视化文档往返字节级一致，`500000` / `500001` 边界分档正确。
  - PostgreSQL 回滚事务彩排：`BEGIN;` 内以 CAS `WHERE`（校验 4 个键均严格等于旧 `256000` 表达式 `d1228c4ea08d`）执行 `jsonb ||`，命中 `UPDATE 1`，逐键比对 13 个键确认仅 4 个目标键变更、其余 9 个键未变；同事务内试跑回滚 CAS `UPDATE` 同样命中 `UPDATE 1` 且 `value::jsonb` 与原值完全一致，随后 `ROLLBACK`。
- 备份目录：`/home/flintylemming/appdata/8850-new-api/backups/deepseek-500k-20261221/`（`/home/flintylemming/appdata -> /mnt/extend/appdata`，目录 `700`、文件 `600`）：
  - `options-before.sql`（`pg_dump -U root -d newapi -t public.options --data-only --column-inserts`，26497 字节，120 行，含 63 条 `INSERT INTO public.options` 与变更前 `256000` 表达式）；
  - `rollback.sql`（3698 字节，单事务 CAS 回滚 SQL，将 4 个键从 `500000` 恢复回 `256000`）。
- 执行与同步：**2026-12-21T11:03:23Z**（北京 19:03:23 CST）在 8850 PostgreSQL 单事务执行 CAS `UPDATE options SET value = (value::jsonb || jsonb_build_object(...))::text WHERE key = 'billing_setting.billing_expr' AND ...`（4 个键旧值均匹配 `d1228c4ea08d`），确认 `UPDATE 1` 后 `COMMIT`。未重启容器；**2026-12-21T11:03:38Z**（提交后 15 秒）常规 60 秒 `SyncOptions` 周期完成同步（容器日志 `[SYS] 2026/12/21 - 19:03:38 | syncing options from database`），无任何选项重载或计费错误（`11:03:00Z` 后的 `[ERR]` 仅原有 `user 422` 请求已下线模型 `deepseek-v4-flash-0731` / `qwen3.8-27b` 的无分组报错）。
- 验证：
  - `GET http://127.0.0.1:8850/api/pricing`（`2026-12-21T11:04:27Z` 核对，`success: true`，共 14 个模型）：仅 `llm-prime`、`deepseek-flash`、`deepseek-v4.1-flash-1214`、`llm-prime-256k` 四个模型的 `billing_expr` 更新为 `len <= 500000`（`sha256[:12]=c605800dfb45`，`billing_mode: "tiered_expr"`），其余 10 个模型的计费配置与表达式完全不变。
  - ClickHouse `newapi.logs` 消费日志抽查（`type=2`，`2026-12-21 11:03:38–11:05:58 UTC`）：同步瞬间在途的 2 条旧快照请求（`202612211103370143957918268d9d6wNyF0Dbo`、`202612211103377148156068268d9d688KfbSZo`，均发起于 `11:03:37Z` 同步前）按冻结快照以 `d1228c4ea08d` 结算；自 `11:03:43 UTC` 首条新请求起，73 条 `llm-prime`（渠道 44，谷时）消费日志的 `other.expr_b64` 全部解码为新 `500000` 表达式（`sha256[:12]=c605800dfb45`），`matched_tier` 均为 `off_peak_standard`，`quota` 核对 `73/73` 零偏差。代表样本：
    - 首条新规则请求 `202612211103422090740048268d9d6mKs3d3eZ`（`11:03:43 UTC`，`/v1/messages`，`prompt_tokens=197030`，含 `cr=196160`、`cc=832`，`completion_tokens=359`，`group_ratio=1`）：`((197030 - 832) + 359) * 0.2 / 1e6 * 500000 = 19655.7 -> 19656`（实记 `19656`）；
    - 观察窗口最大输入 `202612211103581831245448268d9d6IkAC1nAq`（`11:04:10 UTC`，`prompt_tokens=200626`，`cc=1152`，`completion_tokens=6596`）：`((200626 - 1152) + 6596) * 0.1 = 20607.0 -> 20607`（实记 `20607`）；
    - 高缓存写入样本（`11:05:13 UTC`，`prompt_tokens=131369`，`cc=4800`，`completion_tokens=347`）：`((131369 - 4800) + 347) * 0.1 = 12691.6 -> 12692`（实记 `12692`，验证 `cc * 0` 生效）。
  - 观察窗口内尚未出现 `256000 < prompt_tokens <= 500000` 或 `> 500000` 的线上请求，也暂无另外 3 个模型的线上流量（3 个模型的表达式已在 PostgreSQL 与 `/api/pricing` 内存态验证与 `llm-prime` 完全一致）。
- 回滚：优先执行精确 CAS 回滚 SQL（仅恢复 4 个键，不覆盖 `HolidayCalendar` 等其他选项），随后等待最多 60 秒（`SYNC_FREQUENCY`）并复核 `GET http://127.0.0.1:8850/api/pricing`：

  ```bash
  docker exec -i new-api-postgres psql -v ON_ERROR_STOP=1 -U root -d newapi < /home/flintylemming/appdata/8850-new-api/backups/deepseek-500k-20261221/rollback.sql
  ```

  完整 `options` 表备份位于同目录 `options-before.sql`（仅作兜底参考，不要整表直接覆盖，以免冲掉后续其他选项变更）。

## 33. 2026-12-22 图片总量预算插件上线

- 背景：用户 `liuyun` 的 opencode 会话（渠道 #44，`llm-prime`）在 `2026-12-22 01:48:28–01:50:03 UTC` 连续 6 次返回 400：`Request decoded media exceeds VLLM_MAX_MEDIA_REQUEST_DECODE_BYTES=715827880 (719205504 bytes)`。同类报错此前还有 12-10 的 12 次、12-15 的 36 次、12-16 的 36 次。vLLM 对请求内每张图按 `宽 × 高 × 4` 累加，与文件大小无关，1920×1080 最多 86 张；代理客户端每轮重发全部历史截图，超限后重试无效。渠道 #44 已绑定的 `image-compress`（`rp_bcycaz2q`，`maxSide` 2048、`minBytes` 20 MiB）按单张判断，1080p 截图不触发，6 次请求的 `effects` 均为 0。
- 未调高 vLLM 上限的原因：该上限来自上游安全修复 vllm-project/vllm#61226，防止单请求耗尽 API 服务主机内存。同版本镜像（v0.35.0，无 GPU 临时容器）实测，86 张 1080p 内存峰值 1.58 GiB，258 张（2 GiB 上限）4.51 GiB；调高还需重建 vLLM 容器，上次冷启动约 18.5 分钟。
- 改动：新增内置请求插件 `image-budget` 1.0.0（`plugins/tasks/image-budget/`，功能提交 `9280d4d26`，直接提交到 `internal-custom`）。在 `outbound` 阶段累加图片解码量，超过 `maxBytes`（默认 660000000）时从最早的图片开始换成文字说明；按 `batchPercent`（默认 25%）成批移除，两批之间移除的图片不变，以保住上游前缀缓存；最后一条用户消息和模型最近一次输出之后的图片不动。`optional: true`，插件失败时请求照原样发出。
- 上线方式：**未构建镜像、未打 tag、未重启容器**。`new-api` 仍为 §31 的镜像（`v1.0.0-rc.53-internal.20261220`），插件以数据库覆盖层写入 PostgreSQL：
  - `2026-12-22T02:48:06Z` 写入 `task_plugins`（`source_hash` `42b00c030961…`，与仓库文件一致），等待超过一个 30 秒插件同步周期，无加载错误；
  - 随后在 `options.request_plugin_setting.instances` 追加实例 `rp_imgbudgt`（`Image budget (vLLM ch44/45)`，默认配置），`02:49:12Z` 前完成同步；
  - `2026-12-22T02:49:12Z` 绑定渠道：#44 `request_plugins` 为 `["rp_bcycaz2q","rp_imgbudgt"]`，#45 为 `["rp_imgbudgt"]`。更新均以旧值 CAS 校验，单事务执行。
- 验证：
  - `go test ./...` 55 个包通过。
  - 隔离彩排：线上同一镜像 + PostgreSQL 15 + 模拟上游（图片检查用 vLLM 0.35.0 的 `ImageMediaIO` / `MediaDecodedBudget`），执行与线上相同的 SQL。启用前 #44、#45 的 87 张请求均返回与线上相同的 400；启用后 #44 的 5 / 79 张原样通过，87 张保留 67 张、130 张保留 70 张通过，#45 的 87 张保留 67 张通过。重复执行被 CAS 拦截，回滚后恢复原行为。
  - 线上：截至 `02:51:56Z`，#44 有 208 个请求经过插件，全部为消费日志、`effects` 为 0，#44 / #45 自 `02:49:12Z` 起无错误日志；未触发时插件耗时中位数约 3 ms（119 个请求样本）。彩排中触发时插件耗时约 1.9–2.6 s。
- 遗留：线上尚未出现超限请求，真实移除行为只在彩排中验证；#45 启用后尚无流量。最新一轮输入自身超限时不会移除，vLLM 仍会返回 400。以后镜像内置该插件后，数据库中的 1.0.0 仍优先生效，升级插件版本时需同时更新或删除数据库版本。
- 备份与回滚：`/home/flintylemming/appdata/8850-new-api/backups/image-budget-20261222/`（目录 `700`、文件 `600`），含变更前的 `options` / `task_plugins` 导出、渠道设置、实例列表、三段变更 SQL 和 `rollback.sql`。回滚以 CAS 恢复两个渠道和实例列表并停用插件，无需重启；若之后改过这些设置则报错退出：

  ```bash
  docker exec -i new-api-postgres psql -v ON_ERROR_STOP=1 -U root -d newapi < /home/flintylemming/appdata/8850-new-api/backups/image-budget-20261222/rollback.sql
  ```
