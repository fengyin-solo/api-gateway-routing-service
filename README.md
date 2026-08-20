# API 网关（apigw）

轻量 API 网关服务：路由规则、上游服务、限流策略、鉴权凭证、访问日志、插件、健康检查与熔断器管理，内置网关转发决策链路（路由匹配 → 鉴权 → 限流 → 熔断 → 上游解析）、配置导入导出、配置一致性校验与多维度统计。

纯 Go 标准库实现（`net/http` + 标准库），零第三方依赖，内存存储。

## 运行

```bash
go run ./cmd/server
# 或
go build -o server ./cmd/server && ./server
```

环境变量：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `ADDR` | `:8080` | 完整监听地址（覆盖 PORT） |
| `MAX_PAGE_SIZE` | `100` | 分页最大条数 |
| `ADMIN_TOKEN` | `admin-token` | 管理端接口鉴权令牌 |
| `TIMEOUT_MS` | `3000` | 默认超时（毫秒） |
| `LOG_LEVEL` | `info` | 日志级别（debug/info/warn/error） |

## 业务说明

- **管理端鉴权**：所有 `/api/*` 管理接口需携带 `X-Admin-Token` 请求头（值为 `ADMIN_TOKEN`）；网关代理接口 `/api/gateway/request` 为公开接口。
- **网关转发链路**：`POST /api/gateway/request` 依次执行路由匹配（按优先级）→ 鉴权（`auth_required` 时校验 API Key）→ 限流（令牌桶 / 滑动窗口）→ 熔断检查 → 上游解析，全程记录访问日志。
- **路由匹配**：支持精确路径与 `*` 通配符前缀匹配，支持 `ANY` 方法，多条命中时取优先级最高者。
- **限流算法**：`token_bucket`（令牌桶，支持突发容量）与 `sliding_window`（滑动窗口），按「限流规则 + 凭证」维度隔离计数。
- **熔断器状态机**：`closed → open`（连续失败达阈值）→ `half_open`（冷却后）→ `closed`（半开成功达阈值）/ `open`（半开失败）。
- **健康检查**：连续失败达阈值自动将上游标记为 `unhealthy`。
- **配置校验**：`GET /api/gateway/validate` 检测孤立路由、孤立上游、不健康上游等错误与告警。
- **导入导出**：`GET /api/gateway/export` / `POST /api/gateway/import` 支持全量配置快照迁移。

## API 一览

### 网关代理（公开）

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/gateway/request` | 网关转发决策（method/path/api_key/client_ip） |

### 路由（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/routes` | 创建路由 |
| `GET /api/routes` | 分页查询路由 |
| `GET /api/routes/{id}` | 查询单个路由 |
| `PUT /api/routes/{id}` | 更新路由 |
| `DELETE /api/routes/{id}` | 删除路由 |

### 上游（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/upstreams` | 创建上游 |
| `GET /api/upstreams` | 分页查询上游 |
| `GET /api/upstreams/{id}` | 查询单个上游 |
| `PUT /api/upstreams/{id}` | 更新上游 |
| `DELETE /api/upstreams/{id}` | 删除上游 |
| `POST /api/upstreams/{id}/status` | 变更状态（healthy/unhealthy/disabled） |

### 限流（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/rate-limits` | 创建限流策略 |
| `GET /api/rate-limits` | 分页查询限流策略 |
| `GET /api/rate-limits/{id}` | 查询单条限流策略 |
| `DELETE /api/rate-limits/{id}` | 删除限流策略 |
| `POST /api/rate-limits/{id}/status` | 启停限流策略 |

### 凭证（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/credentials` | 创建凭证（未指定 APIKey 自动生成） |
| `GET /api/credentials` | 分页查询凭证 |
| `GET /api/credentials/{id}` | 查询单个凭证 |
| `DELETE /api/credentials/{id}` | 删除凭证 |
| `POST /api/credentials/{id}/revoke` | 吊销凭证 |
| `POST /api/credentials/{id}/activate` | 启用凭证 |

### 访问日志（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `GET /api/access-logs` | 分页查询日志 |
| `GET /api/access-logs/{id}` | 查询单条日志 |
| `DELETE /api/access-logs/{id}` | 删除日志 |
| `POST /api/access-logs/cleanup` | 清理指定时间之前的日志 |

### 插件（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/plugins` | 创建插件 |
| `GET /api/plugins` | 分页查询插件 |
| `GET /api/plugins/{id}` | 查询单个插件 |
| `PUT /api/plugins/{id}` | 更新插件 |
| `DELETE /api/plugins/{id}` | 删除插件 |

### 健康检查（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/health-checks` | 创建健康检查 |
| `GET /api/health-checks` | 分页查询健康检查 |
| `GET /api/health-checks/{id}` | 查询单个健康检查 |
| `DELETE /api/health-checks/{id}` | 删除健康检查 |
| `POST /api/health-checks/{id}/run` | 执行一次健康检查 |

### 熔断器（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/circuit-breakers` | 创建熔断器 |
| `GET /api/circuit-breakers` | 分页查询熔断器 |
| `GET /api/circuit-breakers/{id}` | 查询单个熔断器 |
| `DELETE /api/circuit-breakers/{id}` | 删除熔断器 |
| `POST /api/circuit-breakers/{id}/record` | 记录调用结果 |

### 网关配置（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `GET /api/gateway/export` | 导出全量配置 |
| `POST /api/gateway/import` | 导入配置 |
| `POST /api/gateway/match` | 路由匹配预览 |
| `GET /api/gateway/validate` | 配置一致性校验 |

### 统计（管理端）

| 方法 路径 | 说明 |
|-----------|------|
| `GET /api/stats/route-hits` | 路由命中统计 |
| `GET /api/stats/upstreams` | 上游健康统计 |
| `GET /api/stats/access-logs` | 访问日志汇总 |
| `GET /api/stats/latency` | 延迟分布统计 |
| `GET /api/stats/top-paths` | 高频路径统计 |
