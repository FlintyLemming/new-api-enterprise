# feat/exchange-key

| 项 | 值 |
| -- | -- |
| 分支 | `feat/exchange-key` |
| 基线 | `origin/main` @ `ccd535ef8` |
| 合入 commit | 线性合入（无 merge commit），tip `e4d5ea76` |
| 合入日期 | 2026-08-23 |
| 状态 | `internal-only` |
| 上游 PR | 未提交 |

## 2026-12-20 rc.53 核对

继续保留（部分适配），上游 rc.53 仍无共享 SECRET 派生的 HMAC relay 凭据。

- `middleware/auth.go`：保留 `setupExchangeKey`，按上游 `#8434`（`f45ab1c2d`）将 `TokenAuth()` 401（`MsgTokenInvalid`）回退与 `setupExchangeKey` 403（`MsgAuthUserBanned`）回调切换为 `abortTokenAuthMessage`，并在 `setupExchangeKey` 返回 `true` 后加 `if !c.IsAborted() { c.Next() }`；500 DB 错误保持 `abortWithOpenAiMessage`。在 `middleware/exchange_key_auth_test.go` 新增 `TestExchangeKeyAuthEarlyNativeErrorUsesPluginEnvelope` 覆盖 401/403 早期原生错误插件响应。
- `controller/log.go`：按上游 `fc1800b39` 错误脱敏约定，将 `GetLogByKey` 的 exchange-key 错误返回从裸 `err.Error()` 改为 `common.ApiError(c, err)`（`model.GetLogsByUserIDAndTokenName` 已走 `formatUserLogs` 自动继承 `formatForViewer`）；在 `controller/billing_exchange_key_test.go` 新增 `TestGetLogByKeyRedactsNetworkErrorForExchangeKey`。
- `controller/billing.go`、`service/billing_session.go`、`service/quota.go`、`model/{log,user}.go` 自动合并通过。

## 2026-11-28 rc.52 核对

继续保留，上游 rc.50–rc.52 仍无共享 SECRET 派生的 HMAC relay 凭据（`#8271` 里的 HMAC 仅用于插件加密工具）。

- `service/quota.go` / `service/exchange_key_quota_test.go`：上游 `#8271` 将 `PreWssConsumeQuota` 签名改为返回 `(int, error)` 供请求插件 report 钩子读取扣费额度，合并保留 exchange-key 跳过 token 行查询的逻辑并同步返回 `(int, error)`，回归测试补齐双返回值接收。
- `middleware/auth.go`：上游 `#8381`（`3a407cc9b`）让已删除账号的 API key 在 `GetUserCache` 返回 `gorm.ErrRecordNotFound` 时统一返回 401；`setupExchangeKey` 的 `GetUserCache` 分支同步补齐 `gorm.ErrRecordNotFound` 返回 `false`（401），消除删除窗口期误报 500 的边界。
- `controller/option.go`、`model/option.go`：与上游请求插件实例配置守卫及 `LoadOptionsFromDatabase` 取并集。
- `web/src/features/system-settings/security/__tests__/exchange-key-settings-section.test.tsx`：上游 `#6999` 移除 `happy-dom` 依赖改用 `jsdom`，测试改为直接使用 Vitest `jsdom` 全局环境，7 个用例全部通过。

## 2026-10-13 rc.44 核对

继续保留。上游 rc.41 的「访问令牌」是面板管理 API 的具名 PAT（JWT 识别 + 作用域），不是 relay 凭据，与本功能不重叠；exchange key 不是 JWT，`TokenOrUserAuth` 不会把它误判为 PAT。

- `middleware/auth.go`：`TokenAuthReadOnly` 的 exchange-key 分支改用上游的 `common.ApiErrorStatus` 响应形状，`TokenAuth` 分支未冲突。
- PAT 路由规则（上游对未声明路由默认拒绝）：`GET /api/option/exchange-key` 需 `option:read`；`PUT /api/option/exchange-key` 为 session-only——该 SECRET 能为任意用户派生 relay key，任何 PAT（含旧版面板令牌）都不能改写。新增 `TestSecretAndExportSettingWritesRequireDashboardSession`（同时覆盖 Langfuse 写入），已用「临时放宽规则后测试失败」确认有效。
- `service/exchange_key_quota_test.go`：上游 `NewBillingSession` 现会读 `i18n.StatedLang(c)`，测试夹具补上 `c.Request`。
- 上游 rc.44 对普通用户日志查询加了最长时间范围；`GET /api/log/token` 的 exchange-key 分支与上游 `GetLogByTokenId` 一致按 `MaxRecentItems` 截取，未受影响。

## 2026-09-09 rc.36 核对

继续保留，上游没有共享 SECRET 派生的免 token 行 HMAC 身份。保留鉴权、用户账单、只读日志、token 配额豁免和专用配置接口。适配上游 `LogOther`：exchange-key 日志查询继续调用用户视图投影，不能泄漏 channel/admin/root/audit 信息。

`model.User.EditWithTx` 自动合并产生了两个 updates map，已合并为一个：保留上游密码/认证版本处理并写入 `concurrent_ip_limit`。封禁用户测试显式初始化 i18n，按英文翻译结果断言，不再依赖测试顺序下的原始 key 回退。验证见 [同步记录](../sync-rc36-2026-09-09.md)。

## 为什么要这个改动

公司内多个内部应用都调用这套 new-api，但 new-api 的令牌是每人一把随机 `sk-<48 位>`，无法在各应用间同步分发。这条 patch 让内部应用在本地用公司 SECRET 计算 `HMAC-SHA256(SECRET, username)`，携带 `Authorization: Bearer sk-<username>-<hmac>` 即可按该用户身份调用 relay，扣费走该用户现有订阅额度和钱包余额，不需要在 `tokens` 表里建 backing token。

不开启（未配 SECRET）时现网普通令牌行为不变。

设计文档：`docs/superpowers/designs/2026-08-20-exchange-key-design.md`。

## 改动内容

- `setting/exchange_key/` — 钥匙解析（从右边取最后一个 `-`，右侧 64 位 hex 为 HMAC，左侧整段为用户名）与配置（option 持久化 + 环境变量优先）
- `middleware/auth.go` — TokenAuth 链路识别 exchange-key 形状，HMAC 校验通过后以该用户身份放行，不创建/不查询 `tokens` 行；失败响应不区分原因
- `service/quota.go`、`service/billing_session.go` — exchange-key 请求跳过 token 行额度扣减，只扣用户额度，沿用用户现有 `BillingSession` 偏好
- `controller/option_exchange_key.go` — 专用 option API，SECRET 不回读明文；通用 option 端点拒绝 exchange-key 配置键
- `controller/billing.go`、`controller/log.go`、`controller/token.go` — exchange-key 可查询该用户的账单统计与按 key 的只读日志；`ff25b154` 修复了该路径原先直接 panic 的问题
- `relay/common/relay_info.go`、`model/log.go` — 日志打 `token_name=exchange-key`，上下文与日志不保存 HMAC 后缀
- `web/src/features/system-settings/security/` — 安全设置页的 exchange-key 区块：开关、secret 生成/保留/清除（`1638b13f` 修复保存后 clear 标志未复位）、调用文档与示例
- 测试：`setting/exchange_key/*_test.go`、`middleware/exchange_key_auth_test.go`、`service/exchange_key_quota_test.go`、`controller/*_exchange_key_test.go` 及前端四个测试文件

## 部署影响

- 新增环境变量 `EXCHANGE_KEY_ENABLED`、`EXCHANGE_KEY_SECRET`；用环境变量配置时后台 UI 锁定对应字段（`ErrSecretLockedByEnv` / `ErrEnabledLockedByEnv`）。也可只走后台 option 配置。
- 无数据库迁移。默认关闭，现网行为不变。
- 换 SECRET 后所有内部应用必须同步重算 HMAC；用户改名后旧钥匙立即失效（HMAC 消息是用户名字节）。

## 与上游的冲突风险

`middleware/auth.go` 的 TokenAuth 是上游高频改动区，合并时保留 exchange-key 分支并确认普通令牌路径语义没被上游改动带偏。`controller/option.go`、`model/option.go` 的键守卫是机械冲突，取并集。`service/quota.go` 计费路径上游也常动，重点确认「跳过 token 行扣费」的判断仍挂在正确的结算点上。

2026-09-01 同步 rc.30 实况：上游 #7076 把普通令牌 `-N` 指定渠道的 `specific_channel_id` context key 换成了 `service.GetChannelConstraints(c).AddPin(...)`（`dto.ChannelPin`，`PinSourceToken`），`exchange_key_auth_test.go` 的断言已改为读 `ResolvedPin()`。另外上游把 web 测试运行器换成了 vitest，本条目的四个前端测试文件已从 `node:test` 转为 vitest 导入（`after` → `afterAll`）。

## 验证方式

```bash
go test ./setting/exchange_key ./middleware -run ExchangeKey
go test ./service -run ExchangeKey
go test ./controller -run ExchangeKey
cd web && bun run typecheck
```

手工验证：配置 SECRET 后用 `sk-<username>-<hex(HMAC-SHA256(SECRET, username))>` 调一次 `/v1/chat/completions`，日志出现 `token_name=exchange-key` 且用户额度减少、`tokens` 表无新行；错误 HMAC 与不存在的用户均 401，封禁用户 403。

## 退出条件

内部专用（依赖公司共享 SECRET 的分发模型），不打算提上游。若内部应用全部迁移到各自持有的普通令牌，可关闭开关后删除整条 patch。
