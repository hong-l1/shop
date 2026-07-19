# K8s 部署准备清单

## 一、基础镜像依赖

| 中间件 | 版本 | K8s 部署方式 |
|--------|------|-------------|
| MySQL | 8.0 | StatefulSet + PVC |
| Redis | 7.x | Deployment (单实例) 或 StatefulSet (哨兵) |
| etcd | 3.5+ | StatefulSet (3节点集群) |
| Elasticsearch | 7.x | StatefulSet (单节点) |
| Kafka | 3.x | StatefulSet (单节点，依赖 ZK 或 KRaft) |
| IK 分词器 | — | ES 插件，需打进镜像 |

> **建议**: 开发环境用 Deployment 单实例，生产环境上 StatefulSet + PVC 持久化。

## 二、11 个微服务清单

| 服务 | 端口 | DB | 依赖中间件 |
|------|------|-----|-----------|
| user | 8000/9000 | shop_user | MySQL, Kafka, etcd |
| goods | 8003/9003 | shop_goods | MySQL, Redis, etcd |
| order | 8002/9002 | shop_order | MySQL, etcd (需发现 goods/cart/coupon) |
| cart | 8006/9006 | shop_cart | MySQL, etcd |
| coupon | 8007/9007 | shop_coupon | MySQL, Kafka, etcd |
| aftersale | 8009/9009 | shop_aftersale | MySQL, etcd |
| search | 8005/9005 | — | ES, MySQL(binlog), etcd |
| flashsale | 8008/9008 | — | Redis, etcd |
| interaction | 原端口 | shop_interaction | MySQL, etcd |
| resource | 8004 | shop_resource | MySQL, 七牛云 |
| callback | 8001 | — | Mock 支付(本地) |

## 三、启动顺序

```
第1层: MySQL → Redis → etcd → ES → Kafka
第2层: user → goods → cart → coupon (基础服务)
第3层: order → aftersale → search → flashsale → interaction → resource
```

> etcd 必须先启动，否则所有服务注册失败。

## 四、每个服务需要准备的 K8s 资源

```
k8s/
├── namespace.yaml                    # shop 命名空间
├── configmap/
│   ├── user.yaml                     # 各服务 YAML 配置 → ConfigMap
│   ├── goods.yaml
│   ├── order.yaml
│   ├── cart.yaml
│   ├── coupon.yaml
│   ├── aftersale.yaml
│   ├── search.yaml
│   ├── flashsale.yaml
│   ├── interaction.yaml
│   └── resource.yaml
├── deploy/
│   ├── etcd.yaml                     # etcd StatefulSet + Service
│   ├── mysql.yaml                    # MySQL StatefulSet + Service
│   ├── redis.yaml                    # Redis Deployment + Service
│   ├── elasticsearch.yaml            # ES StatefulSet + Service
│   ├── kafka.yaml                    # Kafka Deployment + Service
│   ├── user.yaml                     # Deployment + Service
│   ├── goods.yaml
│   ├── order.yaml
│   ├── cart.yaml
│   ├── coupon.yaml
│   ├── aftersale.yaml
│   ├── search.yaml
│   ├── flashsale.yaml
│   ├── interaction.yaml
│   └── resource.yaml
└── sql/
    └── init-job.yaml                 # Job: 执行 db/init/*.sql 初始化数据库
```

## 五、ConfigMap 改造

当前每个服务从 `configs/xxx.yaml` 读配置，部署到 K8s 后改为从 ConfigMap 挂载：

```yaml
# k8s/deploy/user.yaml
spec:
  containers:
  - name: user
    image: shop-user:latest
    volumeMounts:
    - name: config
      mountPath: /app/configs
  volumes:
  - name: config
    configMap:
      name: shop-user-config
```

所有 `localhost` 和硬编码 IP 需要改成环境变量：

```go
// 改造前
etcdClient, _ := clientv3.New(clientv3.Config{
    Endpoints: []string{"43.142.57.35:2379"},
})

// 改造后
etcdClient, _ := clientv3.New(clientv3.Config{
    Endpoints: strings.Split(os.Getenv("ETCD_ENDPOINTS"), ","),
})
```

## 六、健康检查

每个服务需暴露健康检查端点（Kratos 自带）：

```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8000
  initialDelaySeconds: 10
  periodSeconds: 15
readinessProbe:
  httpGet:
    path: /ready
    port: 8000
  initialDelaySeconds: 5
  periodSeconds: 10
```

## 七、资源限制 (建议值)

| 服务 | requests.cpu | requests.mem | limits.cpu | limits.mem |
|------|-------------|-------------|-----------|-----------|
| 微服务(每个) | 100m | 128Mi | 500m | 512Mi |
| MySQL | 500m | 1Gi | 2000m | 2Gi |
| Redis | 100m | 256Mi | 500m | 512Mi |
| ES | 500m | 1Gi | 2000m | 2Gi |
| etcd | 200m | 256Mi | 500m | 512Mi |

## 八、代码改造清单

| 改造项 | 说明 |
|--------|------|
| **IP 环境变量化** | MySQL/Redis/etcd/ES/Kafka 地址从 env 读取 |
| **日志输出** | 改到 stdout（K8s 采集），不要写 log.txt |
| **健康检查端点** | Kratos 自带，确认路由可用 |
| **优雅关闭** | `app.Run()` 处理 SIGTERM，Kratos 自带 |
| **Dockerfile** | 每个服务一个 Dockerfile（多阶段构建） |
| **镜像仓库** | 推送镜像到私有仓库或 Docker Hub |

## 九、部署命令 (示例)

```bash
# 1. 创建命名空间
kubectl apply -f k8s/namespace.yaml

# 2. 部署基础设施
kubectl apply -f k8s/deploy/etcd.yaml
kubectl apply -f k8s/deploy/mysql.yaml
kubectl apply -f k8s/deploy/redis.yaml
kubectl apply -f k8s/deploy/elasticsearch.yaml
kubectl apply -f k8s/deploy/kafka.yaml

# 3. 等待就绪
kubectl wait --for=condition=ready pod -l app=mysql --timeout=120s
kubectl apply -f k8s/sql/init-job.yaml    # 执行建库建表

# 4. 部署 ConfigMap
kubectl apply -f k8s/configmap/

# 5. 按启动顺序部署服务
kubectl apply -f k8s/deploy/user.yaml
kubectl apply -f k8s/deploy/goods.yaml
kubectl apply -f k8s/deploy/cart.yaml
kubectl apply -f k8s/deploy/coupon.yaml
kubectl apply -f k8s/deploy/order.yaml
kubectl apply -f k8s/deploy/aftersale.yaml
kubectl apply -f k8s/deploy/search.yaml
kubectl apply -f k8s/deploy/flashsale.yaml
kubectl apply -f k8s/deploy/interaction.yaml
kubectl apply -f k8s/deploy/resource.yaml

# 6. 验证
kubectl get pods -n shop
kubectl logs -f -n shop deploy/user
```
