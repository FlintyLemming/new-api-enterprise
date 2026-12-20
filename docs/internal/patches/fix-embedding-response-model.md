# fix/embedding-response-model

| 项 | 值 |
| -- | -- |
| 分支 | `fix/embedding-response-model` |
| 基线 | `v1.0.0-rc.52` @ `04dfcbb71`（本地 `main` 仍停在 rc.49 `48a6c87f9`，故直接从 tag 切） |
| 合入 commit | `7c99f406c`（功能提交 `0f6c8e527`）、`4069fd1eb`（修正提交 `0495be806`） |
| 合入日期 | 2026-12-01 |
| 状态 | `upstream-pending` |
| 上游 PR | 未提交 |

## 2026-12-20 rc.53 核对

继续保留，上游 rc.53 未在 OpenAI 兼容 embedding 透传路径补齐顶层 `model`。上游 `#8531`（`b69778632`）在 `relay/channel/openai/relay-openai.go` 仅于 `OaiStreamHandler` 增加 `WithFirstResponsePredicate`，`OpenaiHandler` 的 `case types.RelayFormatEmbedding:` 分支未受影响并自动合并，相关测试通过。

## 为什么要这个改动

Dify 1.7.1 在「OpenAI-API-compatible」供应商里添加 `qwen3-embedding`（Endpoint 指向 8850 网关 `/v1/embeddings`）时，凭据校验报 `Credentials validation failed: invalid response`。

该 Dify 版本同期的 `langgenius/openai_api_compatible` 插件（< 0.0.50）没有重写 `validate_credentials`，直接继承 `dify_plugin` SDK 的 `OAICompatEmbeddingModel.validate_credentials`：HTTP 200、JSON 可解析之后，只要响应顶层没有 `"model"` 键就判定失败。实测网关对 `{"input":"ping","model":"qwen3-embedding"}` 返回 HTTP 200 和完整的 1024 维向量，但顶层只有 `object`、`data`、`usage`。

原因是上游自托管 embedding 服务不返回 `model`，而 `OpenaiHandler` 在 OpenAI 格式、未开 `ForceFormat` 时原样透传上游 body，网关不会补。OpenAI `/v1/embeddings` 规范要求顶层有 `model`，所以由网关补齐，不必升级 Dify 插件，也能兼容其他严格校验 `CreateEmbeddingResponse.model` 的客户端。

## 改动内容

- `relay/channel/openai/relay-openai.go` — `OpenaiHandler` 的 `switch info.RelayFormat` 中新增独立的 `case types.RelayFormatEmbedding:` 分支：当上游响应顶层 `model` 缺失、为 `null` 或空白字符串时，用 `info.GetUpstreamModelName()`（实际发给上游的模型名）写入 `model`；上游自己返回了 `model` 时不动。取值与 Gemini、Ollama embedding 转换时填的 `model` 一致；渠道有模型映射时，客户端看到的是映射后的名字。补写放在 `ObserveResponseModel` 之后，补出来的值不会记成上游返回的模型，不触发模型不一致告警；独立分支也避免 `ForceFormat` 用聊天结构覆盖 embedding 响应。所有把 embedding 交给 `openai.OpenaiHandler` 的渠道（OpenAI、自定义、阿里非多模态、Jina、Cloudflare 等）都受益。
- `relay/response_model_test.go` — `TestEmbeddingResponseBackfillsMissingModel`：通过 `relaycommon.GenRelayInfoEmbedding` 构造真实 `RelayFormatEmbedding` 请求上下文，覆盖 `model` 缺失（含 `ForceFormat: true`）、`null`、空白串、上游已返回五种情况，同时断言向量和 `usage` 原样保留、补写值不进入 `ResponseModel`。

## 部署影响

无数据库迁移、无新设置，不影响计费（usage 推导未改）。需要重新打版本 tag 构建镜像并上线 8850 后才生效。

## 与上游的冲突风险

`relay/channel/openai/relay-openai.go` 的 `OpenaiHandler` 是上游高频改动文件。同步时保留 `switch info.RelayFormat` 中的 `case types.RelayFormatEmbedding:` 分支；如果上游改了透传方式，需重新找到 OpenAI 格式 embedding 响应写回客户端前的位置。

## 验证方式

```bash
go test ./relay/ -run TestEmbeddingResponseBackfillsMissingModel -v
go test ./relay/...
```

上线后在 Dify 1.7.1 的「OpenAI-API-compatible」里重新保存 `qwen3-embedding` 凭据，应不再报 `invalid response`；或直接请求：

```bash
curl -s https://<网关>/v1/embeddings -H "Authorization: Bearer <key>" -H "Content-Type: application/json" \
  -d '{"input":"ping","model":"qwen3-embedding"}' | jq 'del(.data[].embedding) | keys'
```

输出应包含 `"model"`。

## 退出条件

上游在 embedding 透传路径自己补齐 `model`（同步后 `git diff` 确认语义一致），或者所有 embedding 上游都返回 `model` 且内部不再需要兼容老版 Dify 插件。
