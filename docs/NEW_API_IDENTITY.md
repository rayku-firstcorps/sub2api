# New API 请求归属

该功能把 New API 已鉴权的账号关联到 Sub2API 日志。它不验证自然人身份，也不改变 Sub2API 的 API Key 认证、余额、计费去重、用户权限或封禁对象。

## 启用

1. 在两端配置独立的高强度共享密钥，例如用 `openssl rand -hex 32` 生成。Sub2API 读取环境变量 `GATEWAY_NEW_API_IDENTITY_SECRET` 或配置项 `gateway.new_api_identity_secret`。密钥按原始字符串使用，至少 32 字节，首尾不能有空白。不要复用渠道 Key 或 JWT 密钥。
2. 部署 Sub2API 时按项目惯例运行迁移。迁移 251 为三类日志和批量生图任务增加可空字段，252 并发创建日志索引。历史记录保持为空。
3. 在 New API 服务端完成用户和令牌鉴权后，仅对可信的 Sub2API 目标签名。清除外部来访请求中所有 `X-NewAPI-*` 头，使用服务端确认的字段重新构造。不要把签名头跟随重定向发给其他主机。使用 HTTPS 或等效的受保护链路，签名只覆盖下列身份元数据、请求方法和路径，不覆盖请求体和查询参数。
4. 发送一次请求，在两边按 New API 的请求 ID 对照日志。只有新请求能获得关联，不能从共享 Key 还原历史账号。

## 请求头

| 请求头 | 服务端取值 |
| --- | --- |
| `X-NewAPI-User-ID` | 鉴权用户的正整数 ID，以十进制表示，无前导零 |
| `X-NewAPI-Token-ID` | 可选，令牌的正整数数据库 ID。无令牌时省略，禁止发送令牌原文 |
| `X-NewAPI-Request-ID` | New API 的 `logs.request_id`，长度 1 至 64，允许英文字母、数字、点、下划线、冒号和短横线 |
| `X-NewAPI-Timestamp` | 当前 Unix 秒数，与接收端相差不超过 60 秒 |
| `X-NewAPI-Nonce` | 每次转发独立生成的 16 个随机字节，编码为 32 个小写十六进制字符 |
| `X-NewAPI-Signature` | 对下面的 UTF-8 字节串计算 HMAC-SHA256 后的十六进制编码 |

按下列顺序用一个 LF 字节连接八项。最后一项为空时，字符串以最后一个分隔符结束。路径取最终发送的 URL 的 `EscapedPath()`，不含协议、主机和查询串。

```go
payload := strings.Join([]string{
    "newapi-v1", req.Method, req.URL.EscapedPath(), timestamp,
    nonce, requestID, userID, tokenID, // 无令牌时 tokenID 为 ""
}, "\n")
mac := hmac.New(sha256.New, []byte(secret))
mac.Write([]byte(payload))
signature := hex.EncodeToString(mac.Sum(nil))
```

重试时保留 New API 请求 ID，重新生成时间戳、随机数和签名。同一个请求 ID 可以对应多次上游尝试。WebSocket 以握手请求为粒度。

## 查询与故障处理

- 完整管理员可在用量表、运维错误日志和关键词拦截日志查看外部账号及复制请求 ID。用量导出包含这三个字段。各类日志仍受原有开关和保留策略控制。
- `GET /api/v1/admin/usage?new_api_user_id=42&new_api_request_id=example-123` 精确筛选用量明细。两个条件可以单独使用。运维错误和关键词拦截日志可用现有搜索框查找。
- 未配置密钥时，身份头会被移除且不产生归属。即使配置了密钥，完全不带身份头的请求仍按原有规则处理。若只允许 New API 接入，需要另外限制网关来源并保管好共享的 Sub2API Key。
- 启用后，已知身份头不完整、重复、过期、签名错误或随机数重复会返回 401。Redis 防重放检查不可用时，带有效签名的请求返回 503。不要把签名、密钥、令牌或身份证件写入日志。
