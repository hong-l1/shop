# User 服务架构文档

## 一、总体架构

```
请求 → HTTP/gRPC → server/ → service/ → biz/ → data/ → MySQL/Redis/Kafka
       (传输层)    (中间件)   (协议转换)  (业务)   (持久化)
```

遵循 Kratos v3 分层架构，核心原则：**biz 层不 import GORM、Kafka、Redis**，所有基础设施依赖通过接口反转。

---

## 二、调用链路（自顶向下）

### 2.1 API 定义 — `api/user/v1/user.proto`

定义 6 个 RPC 方法，同时支持 gRPC 和 HTTP REST：

| RPC | HTTP 路由 | 说明 |
|-----|----------|------|
| `Login` | `POST /v1/user/login` | 用户登录 |
| `UserRegister` | `POST /v1/user/register` | 普通用户注册 |
| `AdminRegister` | `POST /v1/admin/register` | 管理员注册 |
| `UpdatePassword` | `POST /v1/user/updatepassword` | 修改密码 |
| `UpdateInfo` | `POST /v1/user/update` | 修改信息 |
| `GetUserInfo` | `GET /v1/user/info/{id}` | 查看用户 |

### 2.2 配置 — `configs/user.yaml`

```yaml
server:  http(0.0.0.0:8000) + grpc(0.0.0.0:9000)
data:    MySQL(shop_user) + Redis
auth:    JWT HS256, secret + 7200s过期
kafka:   43.142.57.35:9092, topic=user.registered
etcd:    43.142.57.35:2379, 服务注册发现
```

### 2.3 启动入口 — `cmd/user/main.go`

```
flag.Parse → 打开日志文件 → 创建 slog.Logger → 加载 yaml 配置
→ 连接 etcd → wire DI 组装 → app.Run()
```

### 2.4 DI 链路 — `cmd/user/wire.go` + `wire_gen.go`

```
conf.Server / Data / Auth / Kafka / Registry / Logger
  → NewData → *Data (DB+Redis)
    → NewUserRepo(data)                → UserRepo
    → NewOutboxRepo(data, topic)       → OutboxRepo
    → NewKafkaProducer(kafka, data)   → kafka.Writer
    → NewOutboxPoller(outboxRepo, producer, logger) → *OutboxPoller
      → NewUserUsecase(repo, data, outbox, topic)   → *UserUsecase
        → NewUserServiceService(usecase, auth)       → *UserServiceService
          → NewGRPCServer + NewHTTPServer            → [HTTP+gRPC]
            → newApp()                               → *kratos.App
```

---

## 三、biz 层 — 业务核心

biz 层定义**领域模型**和**接口**，不依赖任何基础设施。

### 3.1 文件结构

| 文件 | 内容 | 行数 |
|------|------|------|
| `tx.go` | `TxManager` 事务接口 | 11行 |
| `outbox.go` | `OutboxEntry` 领域模型 + `OutboxRepo` 接口 | 36行 |
| `biz.go` | Wire ProviderSet + topic 提取 | 12行 |
| `user.go` | `User` 模型 + `UserRepo` 接口 + `UserUsecase` 业务方法 | 165行 |

### 3.2 TxManager — 事务抽象

```go
type TxManager interface {
    WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
```

biz 层只说"我需要事务"，不说怎么实现。具体实现在 `data.Data.WithTx`。

### 3.3 OutboxEntry — 发件箱领域模型

```go
type OutboxEntry struct {
    ID      int64         // 自增ID，Poller 用来 MarkSent/Failed
    Payload string        // JSON 消息体，内含 message_id
    Status  OutboxStatus  // 0=待发, 1=已发, -1=死信, 2=发送中(已认领)
    Retries int           // 重试次数，Poller 用于决策
}
```

精简原则：
- `MessageID` — 砍。Payload JSON 里已有 `message_id`，data 层自动提取
- `Topic` — 砍。data 层通过构造函数注入，领域层不关心
- `CreatedAt` — 砍。纯审计字段，领域逻辑从不读取
- `Retries` — 保留。Poller 靠它决定"继续重试还是放弃"

### 3.4 OutboxRepo — 接口定义

```go
type OutboxRepo interface {
    Insert(ctx, entry)                        // 写入待发记录
    ClaimPending(ctx, limit) ([]*Entry)        // 原子认领 pending → sending，事务提交即释放锁
    MarkSent(ctx, id)                         // 标记已发送
    MarkFailed(ctx, id)                       // 标记失败（死信）
    IncrementRetries(ctx, id)                 // 重试次数 +1
}
```

### 3.5 User — 领域模型

```go
type User struct {
    ID           int64
    Name         string
    Password     string
    Avatar       string
    Sex          int32
    Role         string
    SecretAnswer string
}
```

精简掉了 `Phone`、`CreateTime`、`UpdateTime`——领域模型只放业务关心的字段。

### 3.6 UserRepo — 接口定义

```go
type UserRepo interface {
    FindByID(ctx, id) (*User, error)
    FindByName(ctx, name) (*User, error)
    CreateUser(ctx, *User) (*User, error)
    UpdateUser(ctx, *User) (*User, error)
    UpdatePassword(ctx, id, password) error
    DeleteUser(ctx, id) error
    AdminExists(ctx) (bool, error)
}
```

### 3.7 UserUsecase — 5 个业务方法

| 方法 | 流程 | 关键点 |
|------|------|--------|
| `Login` | `FindByName → CheckPassword → 返回user` | 不生成 token，token 是 service 层的事 |
| `Register` | `HashPwd → WithTx(CreateUser → 非admin则OutboxInsert)` | 数据库唯一索引保证原子性（不再先查后插），admin 不触发 Kafka 事件 |
| `UpdatePassword` | `FindByID → 比对密保答案 → HashPwd → UpdatePassword` | 需要旧密保验证 |
| `UpdateInfo` | `FindByID → 按非零值覆盖 → UpdateUser` | 仅覆盖传了的字段 |
| `GetUserInfo` | `FindByID` | 一行转发 |

**Register 方法 — 完整流程**：

```
1. HashPassword(明文) → bcrypt 哈希
2. uuid.New() → messageID（写入 Payload，供消费者去重）
3. WithTx {
      CreateUser → 失败? isDuplicateKeyError(MySQL 1062) ?
        → 是: 返回 ErrUserAlreadyExists
        → 否: 返回原始错误回滚事务
      user.Role == "admin" ?
        → 是: return nil（跳过 Outbox，不发 Kafka）
      payload = json.Marshal({message_id, user_id, user_name, timestamp})
      Outbox.Insert({Payload})
   }
```

### 3.8 isDuplicateKeyError — MySQL 1062 检测

```go
func isDuplicateKeyError(err error) bool {
    var mysqlErr *mysql.MySQLError
    return goerrors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
```

替代"先查后插"的 TOCTOU 竞态方案。唯一索引是真正的原子性保证。

---

## 四、data 层 — 持久化实现

data 层是唯一能 import GORM/Kafka/Redis 的地方，所有 biz 接口在此落地。

### 4.1 data.go — 基础设施容器 + 事务实现

```go
type Data struct {
    db            *gorm.DB
    rdb           *redis.Client
    kafkaProducer *kafka.Writer
    logger        *slog.Logger
}
```

**事务机制**：

```go
type txKey struct{}  // 私有 key，外部不可伪造

func (d *Data) DB(ctx context.Context) *gorm.DB {
    if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
        return tx.WithContext(ctx)    // 在事务里 → 返回 TX
    }
    return d.db.WithContext(ctx)      // 不在事务里 → 返回普通 DB
}

func (d *Data) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
    return d.db.Transaction(func(tx *gorm.DB) error {
        return fn(context.WithValue(ctx, txKey{}, tx))
    })
}
```

biz 层调用 `tm.WithTx(ctx, fn)` → `Data.WithTx` 开启 GORM 事务 → 把事务 `*gorm.DB` 塞进 context → fn 内所有 `DB(ctx)` 返回同一个事务连接 → fn 返回 nil 则 Commit，返回 err 则 Rollback。

**初始化**：`NewData` 从 `conf.Data` 读取 DSN 和 Redis 地址，不再硬编码。返回 cleanup 函数释放资源。

### 4.2 user.go — UserRepo 的 GORM 实现

**PO（持久化对象）**：

```go
type userPO struct {
    ID, Name, Password, Avatar, Sex, Role, SecretAnswer
    CreateTime int64 `gorm:"autoCreateTime:milli"`
    UpdateTime int64 `gorm:"autoUpdateTime:milli"`
}
```

**PO ↔ Biz 转换**：

- `toBiz()` → `userPO → biz.User`（`CreateTime`/`UpdateTime` 不映射）
- `toPO()` → `biz.User → userPO`

**7 个 CRUD 方法**：

| 方法 | SQL 等价 | 说明 |
|------|---------|------|
| `FindByID` | `SELECT * WHERE id=?` | |
| `FindByName` | `SELECT * WHERE name=?` | `name` 有唯一索引 |
| `CreateUser` | `INSERT INTO users` | 失败返回 MySQL 错误，biz 层转 1062 |
| `UpdateUser` | `UPDATE users SET ... WHERE id=?` | 改后重查一次返回最新数据 |
| `UpdatePassword` | `UPDATE users SET password=? WHERE id=?` | 只改密码字段 |
| `DeleteUser` | `DELETE FROM users WHERE id=?` | API 未暴露 |
| `AdminExists` | `SELECT COUNT(*) WHERE role='admin'` | 用于启动引导模式 |

### 4.3 outbox.go — OutboxRepo 的 GORM 实现

**PO**：

```go
type outboxPO struct {
    ID        int64     `gorm:"primaryKey;autoIncrement"`
    MessageID string    `gorm:"uniqueIndex"`     // 从 Payload JSON 提取
    Topic     string                             // 构造时注入
    Payload   string    `gorm:"type:text"`
    Status    int8      `gorm:"default:0"`       // 0=pending, 1=sent, -1=failed
    Retries   int
    CreatedAt time.Time `gorm:"autoCreateTime"`   // 审计留痕
}
```

**转换**：

```go
toBiz()      // outboxPO → OutboxEntry（只映射 ID/Payload/Status/Retries）
toOutboxPO() // OutboxEntry → outboxPO
             // MessageID = 从 Payload JSON 自动提取 "message_id"
             // Topic     = r.topic（构造函数注入）
```

**Topic 注入**：

```go
type outboxRepo struct {
    data  *Data
    topic string       // NewOutboxRepo(data, topic) 时注入
}
```

**5 个方法**：

| 方法 | SQL | 说明 |
|------|-----|------|
| `Insert` | `INSERT INTO outbox` | 事务内调用 |
| `ClaimPending` | 事务内 `SELECT ... FOR UPDATE SKIP LOCKED` + `UPDATE SET status=2`，提交后立即释放锁 | 原子认领，发 Kafka 时不持有 DB 锁 |
| `MarkSent` | `UPDATE outbox SET status=1` | 投递成功 |
| `MarkFailed` | `UPDATE outbox SET status=-1, retries+1` | 超过重试次数 |
| `IncrementRetries` | `UPDATE outbox SET retries+1` | 失败但未超限 |

### 4.4 outbox_poller.go — Kafka 生产者 + 异步轮询

**生产者创建**：

```go
func NewKafkaProducer(c *conf.Kafka, d *Data) *kafka.Writer {
    w := &kafka.Writer{
        Addr:      kafka.TCP(c.Brokers...),
        Topic:     c.Topic,
        BatchSize: 1,  // 逐条发送，保证顺序
    }
    d.kafkaProducer = w
    return w
}
```

**轮询循环**：

```
每 5 秒 flush 一次：
  1. ClaimPending(100) → 事务内 SELECT FOR UPDATE SKIP LOCKED → UPDATE status=2(sending) → COMMIT(释放锁)
  2. 无锁 SELECT 逐条 producer.WriteMessages(msg)（全程不持有 DB 锁）
     ├─ 成功 → MarkSent(id)                     status=1 ✅
     └─ 失败 → retries >= 3 ?
               ├─ 是 → MarkFailed(id)           status=-1 ❌ 永久放弃
               └─ 否 → IncrementRetries(id)     等待下次重试
```

每条消息最多尝试 **4 次**（retries: 0→1→2→3，第 4 次失败放弃）。

---

## 五、server 层 — 传输层

### 5.1 HTTP Server — `http.go`

中间件链路：

```
请求 → Recovery → Metrics(OTEL) → JWT 校验 → AdminRegisterGuard → Validator → 业务处理
```

JWT 白名单（跳过鉴权）：`Login`、`UserRegister`、`AdminRegister`

`AdminRegisterGuard`：系统无 admin 时允许无鉴权注册（bootstrap 模式），有 admin 后要求 admin JWT。

### 5.2 gRPC Server — `grpc.go`

中间件链路：

```
请求 → Recovery → Metrics(OTEL) → Validator → 业务处理
```

### 5.3 中间件 — `middlerware.go`

| 中间件 | 位置 | 逻辑 |
|--------|------|------|
| `JWTAuth` | HTTP+gRPC | 提取 Bearer token → `jwt.ParseToken` → 注入 ctx（user_id, user_name, role） |
| `validatorFunc` | HTTP+gRPC | `fieldbehavior.ValidateRequiredFields` 校验 proto 必填字段 |
| `AdminRegisterGuard` | HTTP only | 无 admin 时开放注册，有 admin 时要求 JWT + admin 角色 |

JWT 工具函数统一在 `internal/pkg/jwt/jwt.go`：

| 函数 | 说明 |
|------|------|
| `GenerateToken(userID, username, role, secret, expireIn)` | 生成 JWT |
| `ParseToken(token, secret)` | 验证 + 解析 JWT |
| `ExtractToken(authHeader)` | 从 `Bearer xxx` 提取 token |

### 5.4 httpresponse.go — 统一响应格式

```json
{
    "code": 200,
    "msg": "success",
    "data": { ... }
}
```

gRPC status code → HTTP status code 自动映射（NotFound→404, Unauthenticated→401, etc.）。

### 5.5 Metrics

HTTP 和 gRPC 均启用 OTEL 指标：

```go
_metricSeconds  = DefaultSecondsHistogram(meter, "http_server_requests_seconds")
_metricRequests = DefaultRequestsCounter(meter, "http_server_requests_total")
```

记录每个请求的耗时分布（P50/P95/P99）和 QPS。

---

## 六、service 层 — 协议转换

`internal/user/service/userservice.go`：protobuf 消息 ↔ biz 领域模型 + JWT 生成。

```
Login(req)        → userUc.Login → jwt.GenerateToken → LoginRes
UserRegister(req) → userUc.Register(Role="user")     → RegisterRes
AdminRegister(req)→ userUc.Register(Role="admin")    → RegisterRes
UpdatePassword    → userUc.UpdatePassword            → UpdatePasswordRes
UpdateInfo(req)   → userUc.UpdateInfo                → UpdateInfoRes
GetUserInfo(req)  → userUc.GetUserInfo               → UserInfoRes
```

---

## 七、Kafka 消息链路

```
user 服务（生产者）                      coupon 服务（消费者）
┌──────────────────────┐              ┌────────────────────────┐
│ Register()           │              │ Consumer.Start()       │
│   ├─ CreateUser      │              │   reader.ReadMessage() │
│   └─ Outbox.Insert ──┼──┐           │   ↓                   │
│                      │  │           │ 解析 UserRegisteredEvent│
│ OutboxPoller.Start() │  │           │   ↓                   │
│   每5秒轮询 outbox表  │  │           │ 去重 (message_id)     │
│   取status=0的记录    │  │           │   ↓                   │
│   producer.Write ────┼──┼──Kafka→   │ AutoIssueNewUserCoupons│
│   MarkSent(1)        │  │user.      │   ↓                   │
└──────────────────────┘  │registered │ 给新用户发优惠券        │
                          │topic      └────────────────────────┘
```

| 角色 | 文件 | 组件 |
|------|------|------|
| 生产者创建 | `data/outbox_poller.go:18` | `NewKafkaProducer()` → `kafka.Writer` |
| 生产者发送 | `data/outbox_poller.go:91` | `producer.WriteMessages()` |
| 消费者 | `internal/coupon/biz/consumer.go:29` | `kafka.NewReader()` |

**Payload 格式**：

```json
{
    "message_id": "uuid",
    "user_id": 42,
    "user_name": "张三",
    "timestamp": 1752986400000
}
```

---

## 八、关键设计决策

| 决策 | 选型 | 原因 |
|------|------|------|
| 密码存储 | bcrypt | 抗暴力破解，`hash.HashPassword` |
| JWT 算法 | HS256 | 对称加密，微服务内部够用 |
| 用户名唯一性 | MySQL unique 索引 + Error 1062 检测 | 原子操作，无竞态 |
| 消息可靠性 | Transactional Outbox | 事务内写 outbox 表，Poller 异步投递 |
| 消息去重 | message_id + 消费者 dedup | 双重保障 |
| 多实例轮询 | SKIP LOCKED | 避免锁竞争，水平扩展安全 |
| 依赖注入 | Google Wire | 编译期检查，零运行时开销 |
| 服务发现 | etcd | Kratos 原生支持 |
| 日志 | slog JSON | 结构化日志 + OpenTelemetry 链路追踪 |
| 指标 | OTEL | P50/P95/P99 耗时 + QPS |
| 密码脱敏 | `klog.FilterKey("password")` | 日志不输出密码 |
| 领域模型精简 | 砍掉 Phone/CreateTime/UpdateTime/CreatedAt/MessageID/Topic | 只留业务关心的字段 |
