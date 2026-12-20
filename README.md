# new-api (internal-custom fork)

本项目 fork 自 [QuantumNous/new-api](https://github.com/QuantumNous/new-api)，是一个 AI API 网关/代理，将 OpenAI、Claude、Gemini、Azure、AWS Bedrock 等 40+ 上游 AI 服务聚合在统一 API 之后，提供用户管理、计费、限流和管理后台。

本分支（`internal-custom`）是**内部部署使用的长期定制分支**，上游的完整介绍、文档、部署指南请直接看[上游仓库](https://github.com/QuantumNous/new-api) 和 [官方文档](https://docs.newapi.ai/)。本 README 只介绍相对上游**改了什么、加了什么**。

- 当前上游基线：`v1.0.0-rc.53`
- 完整改动台账：`docs/internal/`（仅存在于本分支）

## 相对上游的主要改动

### 新增功能

1. **Langfuse OTLP 对话追踪**（可选，默认关闭）
   完整的请求级追踪导出管线：OTLP HTTP exporter、采样、敏感信息脱敏、4 MiB 内容上限、15s 退出排空，按协议聚合输入/输出，在结算点快照真实计费用量并按 audio/text 拆分归因。管理后台提供独立的设置页（含容量提示与开关确认）。内部部署已接入 Langfuse 用于审计与成本分析。

2. **订阅重置卡（Subscription Reset Card）**
   管理员直接向指定用户发放"重置卡"（单次 1–100 张），用户在钱包页自助核销：将名下某个有效订阅的当前周期已用额度清零并重启重置周期。核销走事务内 FIFO 选卡 + 行锁 + CAS 状态翻转，管理端提供独立页面（列表、搜索、批量禁用、软删）。上游的周期重置任务不受影响。

3. **用量统计缓存口径全局归一化开关**
   管理员可选择 log 表 `prompt_tokens` 的落库口径：上游原始 / 统一不含缓存 / 统一含缓存。只影响后台统计与展示，**不触碰计费、客户端响应和 Langfuse 导出**；换算结果与跳过原因写入 `other.admin_info.stats_normalization` 供管理员审计。

4. **Exchange Key 鉴权（内部应用接入）**
   内部应用可用共享 SECRET 派生 per-user HMAC key 直接调用 relay API，无需为每个用户创建和保管独立令牌；服务端只存 HMAC 不存明文，账单归属到真实用户，用户安全设置页可查看调用说明和轮换密钥。用户账单统计、额度扣减等路径均已适配。

5. **每用户并发客户端 IP 数限制**
   滑动窗口内限制单个用户可同时使用的客户端 IP 数量（relay API），支持全局白名单和按用户覆盖，防止账号被多人共享使用。

6. **中国大陆节假日峰谷计价（`is_workday`）**
   计费表达式新增 `is_workday(tz)`：法定节假日为非工作日，调休上班日为工作日，其余按周一至周五，可与 `hour()` 组合出"工作日 9–18 点高峰"一类规则。主节点每 6 小时从小米节假日 API 同步日历存入 options，拉取失败保留旧数据（可用 `HOLIDAY_CALENDAR_URL` / `HOLIDAY_CALENDAR_SYNC_ENABLED` 调整）；定价页和可视化编辑器同步支持"工作日状态"条件。

7. **新用户默认订阅（`subscription_setting.new_user_plan_id`）**
   新建账号（含 OIDC/OAuth SSO 自动建号、密码注册、微信、后台创建）在建号事务内自动发放管理员指定的默认订阅套餐（支持已停用套餐），并在订阅管理页「设置」入口配置；外层事务回滚时订阅同步回滚。

### 新增渠道开关

8. **剥离 Claude 计费头（strip Claude billing headers）**
   Claude → 非 Claude 协议转换时，可选择在压平 system 文本时剥离 Claude Code 的计费相关头部，保住前缀缓存命中率。

9. **渠道缓存语义声明（cache_prompt_token_semantic）**
   渠道级声明上游原始计费中 prompt 缓存的语义口径，作为计费/遥测前置声明供 Langfuse 追踪与统计使用。

10. **对话内 system 消息内联（inline_claude_system_messages）**
   Claude Code 会在对话中途插入 `role: system` 消息（token 预算、环境更新等），DeepSeek 一类 chat template 会把所有 system 消息提到开头，导致每轮前缀变化、上游前缀缓存整段失效。开启后把对话中途的 system 消息改写为相邻 user 消息里的 `<system-reminder>` 块，保持前缀稳定。

11. **渠道输出限速（output_tokens_per_second）**
   算力紧张时用限制输出速度代替按次数拒绝请求。渠道设置每秒最多放出多少 token 后，上游仍全速读取，内容先缓存在内存里，再按设定速度逐个事件推给客户端，上游结束后剩余部分继续按速度放完。每个事件的 token 数按文本估算，计费仍以上游 usage 为准。可选对成功的非流式响应补足延迟（`output_pacing_non_stream`）；每条流的缓冲上限由 `OUTPUT_PACING_MAX_BUFFER_MB`（默认 16）控制。覆盖 Chat Completions、Completions、Claude Messages、Responses 与 Gemini 原生接口；Responses WebSocket、Realtime 和图片、音频、embedding 接口不限速。

### 修复与改进

12. **日志耗时毫秒精度**
    消费日志记录 `other.duration_ms`（毫秒级），日志表格、详情、移动端卡片和 CSV 导出优先使用它，旧日志回退秒级 `use_time`；并包含 `fix/sync-task-log-timing` 扩展，使提交时即完成的同步任务同样记录耗时与首字时间（`other.duration_ms` / `other.frt`），异步任务仍不记时间。

13. **流式「完成后客户端断开」不再误记 client_gone**
    Anthropic 流没有 `[DONE]`，扫描器要等上游 EOF。客户端在收到 `message_stop` 后、上游 EOF 前断开时，原逻辑记为 `client_gone` / `context canceled`，已完整交付并计费的请求被当作流式错误。现在若响应已完成则按 `eof` 正常结束；终止事件之前的断开仍记 `client_gone`。

14. **embedding 响应补齐 `model` 字段**
    部分自托管 embedding 上游不返回顶层 `model`，网关原样透传后，老版 Dify（1.7.1 同期的 OpenAI-API-compatible 插件 < 0.0.50）添加模型时凭据校验报 `Credentials validation failed: invalid response`。现在 OpenAI 格式的 embedding 响应缺少 `model`（或为 null、空串）时，用实际请求上游的模型名补上；上游自己返回了的不改，补出来的值也不计入模型不一致告警。

15. **同步任务日志补齐 Token 列（`fix/sync-task-log-tokens`）**
    提交时即成功的任务将结算后的 `input_tokens` / `output_tokens` 用量事实写入消费日志 `prompt_tokens` / `completion_tokens`，使 TypeSafe `jev-*` 等同步任务日志的 Token 列正常显示而非 `-`。

16. **拆分关键接口限流桶并修复前端 429 提示与刷新风暴**
    `POST /api/user/auth/refresh` 与 `GET /api/usage/token/` 不再与登录/注册/2FA/Passkey 等认证敏感接口共用 20 次/20 分钟的 `CriticalRateLimit`（`CT`），分别迁至独立限流桶 `AuthRefreshRateLimit`（`AR`，默认 300 次/10 分钟，可由 `AUTH_REFRESH_RATE_LIMIT*` 配置）与 `TokenUsageRateLimit`（`TU`，默认 300 次/10 分钟，可由 `TOKEN_USAGE_RATE_LIMIT*` 配置），避免内网 NAT 共享出口 IP 下正常额度查询或静默续期把登录接口打成 429；所有登录/凭据/验证接口仍保留 `CriticalRateLimit`。前端同步修复空响应体/反代 HTML 429 暴露裸 Axios 文案的问题（映射为本地化 `Too many requests` 且保留结构化 429 文案），`auth/refresh` 按 `Retry-After` 退避冷却（1–30s，默认 10s）消除级联重试并保持 `_authenticated` 路由 fail-closed，TanStack Query 不再对 429 自动重试。

### 构建与发布

17. **镜像发布到本仓库 GHCR**
    `docker-build.yml`（tag 触发）与 `docker-image-branch.yml`（手动指定分支）改推 `ghcr.io/<owner>/<repo>`，使用内置 `GITHUB_TOKEN` 登录，不依赖 Docker Hub secrets；版本 tag 构建同时发布浮动镜像 `:internal-custom`。

## 分支模型

| 分支 | 说明 |
| -- | -- |
| `main` | 上游镜像，不放任何内部改动，只做快进同步 |
| `internal-custom` | 内部部署实际使用，= `main` + 若干内部 patch 的 merge |
| `<type>/<topic>` | 单个改动的开发分支，从 `main` 切出 |

每次同步上游后逐条核对 `docs/internal/README.md` 台账：已被上游收编的 patch 会移除内部副本并归档；有通用价值的改动会整理后往上游提 PR。

## 免责说明

- 本仓库**所有代码均由 AI（Claude Code）生成或辅助完成**，未经完整人工 code review，不保证质量与安全性，使用前请自行评估。
- 本分支的全部修改**仅为公司内部使用方便**，与上游无关，也不代表上游项目的立场。
- 开源本仓库仅为方便他人参考内部实现思路，**并非一个承诺维护的发行版**；不保证持续同步上游、不保证 issue/PR 得到响应。
- 如有功能需求或发现问题，建议直接向[上游项目](https://github.com/QuantumNous/new-api)提 issue/PR；上游才是唯一权威版本。
- 本项目使用需遵守上游许可证（Apache-2.0）及上游的使用合规要求；下游使用者须自行承担全部责任。
