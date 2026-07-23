# internal/search 模块 — biz 与 data 层解析

项目采用 **Clean Architecture（整洁架构）** 的分层设计，`biz` 和 `data` 分别对应**业务逻辑层**和**数据访问层**。

---

## 整体分层关系

```
server (HTTP/gRPC 入口)
  ↓ 调用
service (服务编排，薄层)
  ↓ 调用
biz (业务逻辑 — SearchUsecase / BinlogSyncer)
  ↓ 依赖
data (基础设施 — ES 客户端初始化、索引创建)
```

`biz` 层不关心请求是怎么进来的（HTTP 还是 gRPC），只处理纯业务逻辑；`data` 层不关心业务怎么用 ES，只负责连接管理和初始化。这种分层使得每一层都可以独立测试和替换。

---

## data 层 (`data/data.go`)

**职责：基础设施初始化与 ES 连接管理**

| 元素 | 说明 |
|---|---|
| `Data` 结构体 | 聚合了 ES 客户端、ES 配置、Logger，是搜索模块的共享资源中心 |
| `NewESClient` | 创建 Elasticsearch v7 客户端，启动时做三件事：① 建立连接、② Ping 验证联通性、③ 如果索引不存在则自动创建 |
| `createGoodsIndex` | 定义 ES 索引 mapping，包含商品字段的分词策略（name 用 `ik_max_word`/`ik_smart` 中文分词，brand 用 keyword + text 多字段，price/stock 用数值类型等） |
| `NewData` | 将 ES 客户端等资源打包成 `Data` 对象，返回一个 `cleanup` 函数用于优雅关闭 |
| Wire 注入 | `ProviderSet = wire.NewSet(NewData, NewESClient)` 供依赖注入使用 |

> **data 层只关心"怎么连接到外部存储"，不包含任何业务规则。**

### ES 索引 Mapping

```json
{
  "mappings": {
    "properties": {
      "id":          { "type": "long" },
      "name":        { "type": "text", "analyzer": "ik_max_word", "search_analyzer": "ik_smart" },
      "price":       { "type": "long" },
      "category_id": { "type": "long" },
      "brand":       { "type": "keyword", "fields": { "text": { "type": "text" } } },
      "stock":       { "type": "integer" },
      "sale":        { "type": "integer" },
      "tags":        { "type": "keyword" },
      "cover_image": { "type": "keyword" },
      "detail_info": { "type": "text" },
      "created_at":  { "type": "date", "format": "epoch_millis" },
      "updated_at":  { "type": "date", "format": "epoch_millis" }
    }
  }
}
```

- `name` 使用 **ik_max_word**（索引时细粒度切分）和 **ik_smart**（搜索时粗粒度切分），适合中文商品搜索
- `brand` 使用 `keyword` + `text` 多字段：精确匹配用 keyword，全文搜索用 text
- `tags` 用 keyword，不做分词，适合精确过滤

---

## biz 层 (3 个文件)

**职责：核心业务逻辑，不依赖具体传输层（HTTP/gRPC）**

### `biz/biz.go` — 依赖注入入口

```go
var ProviderSet = wire.NewSet(NewSearchUsecase, NewBinlogSyncer, ProviderIndex)
```

- 声明 biz 层暴露给 Wire 的 Provider 集合
- `ProviderIndex` 从配置中提取 ES 索引名，作为独立的注入值

---

### `biz/search.go` — 搜索核心用例 (`SearchUsecase`)

搜索模块的**核心业务逻辑**，依赖 `*elastic.Client` + `index string`。

#### 数据结构

| 类型 | 说明 |
|---|---|
| `SearchGoodsParams` | 搜索请求参数（关键词、分类、价格区间、排序、分页） |
| `GoodsDoc` | ES 中的商品文档模型（id、name、price、category_id、brand、stock、sale、tags、cover_image、时间戳） |
| `SearchResult` | 搜索结果（Items 列表 + Total/Page/PageSize 分页信息） |

#### 方法

| 方法 | 功能 |
|---|---|
| `SearchGoods(ctx, params)` | **多条件组合搜索**：关键词多字段匹配（name/brand/tags），分类过滤，价格区间过滤，多种排序方式（价格升/降、销量、新品、相关性评分），支持分页。有关键词时自动对 name 字段加 `<em>` 高亮 |
| `IndexGoods(ctx, doc)` | 索引（写入/更新）单个商品文档到 ES |
| `DeleteGoods(ctx, id)` | 从 ES 删除指定商品文档 |

#### 搜索排序策略

| 排序参数 | 行为 |
|---|---|
| `price_asc` | 按价格从低到高 |
| `price_desc` | 按价格从高到低 |
| `sale_desc` | 按销量降序 |
| `new` | 按创建时间降序（最新优先） |
| 默认（有关键词） | 按 `_score` 相关性评分降序 |
| 默认（无关键词） | 按创建时间降序 |

#### 搜索查询构建

```
BoolQuery
  ├── Must: MultiMatchQuery(keyword, "name", "brand", "tags") — 关键词匹配
  ├── Filter: TermQuery("category_id")                          — 分类过滤
  └── Filter: RangeQuery("price")                               — 价格区间过滤
```

---

### `biz/sync.go` — MySQL Binlog 同步器 (`BinlogSyncer`)

实现了 **CDC（Change Data Capture）** 模式，将 MySQL 商品表的变更实时同步到 ES。

#### 方法

| 方法 | 功能 |
|---|---|
| `Start(ctx)` | 启动 binlog 监听循环：加载 Redis 中上次同步位点 → 创建 BinlogSyncer → 循环读取 binlog 事件 |
| `Stop()` | 优雅关闭 syncer |
| `handleRowsEvent` | 根据事件类型分发处理（见下表） |
| `loadPosition` | 从 Redis 加载上次同步的 binlog 位点 |
| `savePosition` | 将当前 binlog 位点持久化到 Redis |

#### Binlog 事件处理

| 事件类型 | 处理逻辑 |
|---|---|
| `WRITE_ROWS_EVENT` (INSERT) | 解析新行 → 调用 `IndexGoods` 写入 ES |
| `UPDATE_ROWS_EVENT` (UPDATE) | 解析新值（每 2 行为一对 old/new） → 调用 `IndexGoods` 更新 ES |
| `DELETE_ROWS_EVENT` (DELETE) | 解析行 → 调用 `DeleteGoods` 从 ES 删除 |

#### 断点续传

- 同步位点（binlog 文件名 + 偏移量）保存到 Redis
- 重启时从 Redis 加载上次位点，避免全量重同步
- Redis Key 格式：`binlog:pos:{database}:{table}`

#### 辅助函数

| 函数 | 说明 |
|---|---|
| `parseRow(row, fields)` | 将 binlog 原始行数据（`[]interface{}`）映射为 `GoodsDoc` |
| `toInt64(v)` | 类型安全 int64 转换（支持 int64/int32/int/uint32/uint64/float64/float32/string） |
| `toString(v)` | 类型安全 string 转换（支持 string/[]byte/其他） |

---

## 架构要点总结

1. **data 层** = 基础设施，只管连接和初始化，不碰业务
2. **biz 层** = 纯业务逻辑，依赖抽象的 `*elastic.Client` 而非具体传输协议
3. **CDC 同步** = 通过 MySQL binlog 实时同步，Redis 做位点持久化，保证最终一致性
4. **依赖注入** = 全部通过 Google Wire 编译时生成，零运行时反射开销
5. **搜索策略** = 中文分词（IK）+ 多字段匹配 + 多条件过滤 + 灵活排序 + 分页 + 关键词高亮
