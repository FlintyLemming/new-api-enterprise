# fix/stream-client-close-after-complete

| 项 | 值 |
| -- | -- |
| 分支 | 直接提交到 `internal-custom` |
| 基线 | `internal-custom` @ `d27d5d0e0` |
| 合入 commit | 见 README 生效中的 patch 表 |
| 合入日期 | 2026-11-05 |
| 状态 | `upstream-pending`（未提交） |
| 上游 PR | 未提交 |

## 2026-12-20 rc.53 核对

仍为「上游部分修复」，继续保留本地 `eof` 兜底分支。上游 rc.53 的 `sr.Done()` 调用点仍仅有 `relay/channel/dify/relay-dify.go:240` 与 `relay/channel/openai/relay_responses.go:98`，Claude `message_stop` 仍只调用 `MarkCompleted()`。`relay/helper/stream_scanner.go` 自动合并了上游 `MarkNoEvent`（`d05ada256`）与 `WithFirstResponsePredicate`（`#8531`）；复核确认 0 事件流（`ResponseOutcome() == ""`）与 Claude/Bedrock 流中错误（`HasErrors() == true` / `MarkFailed`）均不会触发本地 `eof` 纠正，相关流式测试全部通过。

## 2026-11-28 rc.52 核对

仍为「上游部分修复」，继续保留本地兜底分支。上游 rc.50–rc.52 未新增任何 `sr.Done()` 调用点（仍仅有 `relay/channel/dify/relay-dify.go:240` 与 `relay/channel/openai/relay_responses.go:98`），Claude `relay/channel/claude/relay-claude.go:109` / `relay_responses.go:116` 仍只调用 `MarkCompleted()`。`relay/helper/stream_scanner.go` 仅自动合并了上游 `#8271` 的 `keepAliveWriter(c)` 变更，完成态客户端断开纠正逻辑无冲突，测试通过。

## 2026-11-09 rc.49 核对

上游 #7956 给 Responses、Dify 加了更精确的机制：协议处理在完成事件成功写出后调用 `sr.Done()`，扫描器等所有 goroutine 退出后，再把与之竞争的 `context.Canceled` 纠正为 `done`。Claude `message_stop` 没有接入。原实现在主循环断开分支里提前判断，会抢在上游纠正之前，并把 Responses「完成事件尚未写出就断开」也记成 eof，上游 `TestOaiResponsesStreamHandlerCompletionLifecycle` 有 4 个用例失败。

合并提交 `c334b1f5e` 改为：断开分支照上游记 `client_gone`；所有 goroutine 退出后，若响应已完成、结束原因为 `context.Canceled` 且没有记录错误，调用过 `sr.Done()` 的协议记 `done`，没调用的（Claude 等）记 `eof`。上游用例与本测试都通过；把 eof 分支改回 `client_gone` 后本测试失败。

剩余差异：Claude 的 `message_stop` 已读到但还没写给客户端时断开，仍记 eof，与原实现相同。彻底解决要让 Claude 流处理写出 `message_stop` 后调用 `sr.Done()`，可以与本修复一起提上游。

## 为什么要这个改动

2026-11-05 起，mucr（user 422，channel 44，`/v1/messages`）约 30% 的流式请求日志里 `stream_status` 是 `end_reason=client_gone`、`end_error="context canceled"`、`status=error`，request_policy 记成 `stop / stream_not_successful`。但同一条日志的 `response_status=completed`，usage、计费都完整，用户那边也没有异常。

原因是 Anthropic 流没有 `[DONE]`，扫描器只有等到上游 EOF 才算正常结束。上游发出 `message_stop` 后，new-api 调用 `MarkCompleted()` 并把它转发给客户端。如果客户端收到后马上断开，而上游 EOF 还没到，`StreamScannerHandler` 主循环会先进入 `c.Request.Context().Done()` 分支，记成 `client_gone`。日志里的 `scanner error: use of closed network connection` 来自 cleanup 关闭上游 body。

## 改动内容

`relay/helper/stream_scanner.go`：客户端断开时，如果 `StreamStatus.ResponseOutcome()` 已经是 `completed`，就按 `eof` 结束（`EndError` 为 nil），否则仍记 `client_gone`。cleanup 照常立即关闭上游 body。

带来的效果：日志里 `stream_status.status=ok`，request_policy 记为 success，`perf_metrics` 计为成功样本。这正是 `ClassifyRelayOutcome` 注释所说的语义：已经正常完成的流在 context 取消后仍然算样本。真正在中途断开的请求（还没收到终止事件）不受影响。

测试：`TestStreamScannerHandler_ClientCloseAfterCompletedIsNormalEnd`。

## 部署影响

无数据库迁移，不影响计费。
