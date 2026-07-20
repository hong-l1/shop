# 电商系统前端设计文档

> 日期: 2026-07-20
> 状态: 已确认
> 后端: Go-Kratos 微服务 (11 服务), RESTful HTTP API (`/v1/...`)

---

## 1. 概述

单 Vite + React SPA 应用，同时承载**商城前台**（C 端用户）和**管理后台**（管理员），通过路由前缀 `/admin/*` 隔离。共享 API 层、认证、类型定义和通用组件。

### 1.1 技术栈

| 层 | 选型 |
|---|---|
| 框架 | React 19 + TypeScript 5 |
| 构建 | Vite 6 |
| UI 库 | Ant Design 5 (Design Token 定制商城视觉) |
| 路由 | React Router v7 |
| 客户端状态 | Zustand |
| 服务端状态 | TanStack Query (React Query v5) |
| HTTP | axios + localStorage JWT + 拦截器注入 |
| API 对接 | 手写请求函数, TypeScript interface 手动对齐后端 proto |
| 图表 | @ant-design/charts |
| 测试 | Vitest + React Testing Library + MSW |
| 包管理 | pnpm |

### 1.2 系统边界

前端为纯静态 SPA，Nginx 反向代理 `/v1/*` 到后端微服务网关，其余请求 fallback 到 `index.html`。

---

## 2. 项目结构

```
shop-frontend/
├── index.html
├── vite.config.ts
├── tsconfig.json
├── package.json
├── public/
└── src/
    ├── main.tsx                    # 入口
    ├── App.tsx                     # 路由根组件
    ├── api/                        # axios 请求层
    │   ├── client.ts               # axios 实例 + 拦截器
    │   ├── auth.ts
    │   ├── goods.ts
    │   ├── order.ts
    │   ├── cart.ts
    │   ├── coupon.ts
    │   ├── flashsale.ts
    │   ├── search.ts
    │   ├── interaction.ts
    │   └── aftersale.ts
    ├── types/                      # TS 接口定义 (对齐 proto)
    │   ├── auth.ts
    │   ├── goods.ts
    │   ├── order.ts
    │   ├── cart.ts
    │   ├── coupon.ts
    │   └── ...
    ├── stores/                     # Zustand
    │   ├── authStore.ts
    │   ├── cartStore.ts
    │   └── uiStore.ts
    ├── hooks/                      # 共享 hooks
    │   ├── useAuth.ts
    │   └── useCart.ts
    ├── components/                 # 共享组件
    │   ├── AuthGuard.tsx
    │   ├── AdminGuard.tsx
    │   ├── ErrorBoundary.tsx
    │   ├── GoodsCard.tsx
    │   └── ...
    ├── pages/
    │   ├── auth/                   # 登录/注册 (公用)
    │   │   └── LoginPage.tsx
    │   ├── mall/                   # 商城页面
    │   │   ├── MallLayout.tsx
    │   │   ├── HomePage.tsx
    │   │   ├── GoodsDetailPage.tsx
    │   │   ├── SearchPage.tsx
    │   │   ├── CartPage.tsx
    │   │   ├── CheckoutPage.tsx
    │   │   ├── OrderListPage.tsx
    │   │   ├── OrderDetailPage.tsx
    │   │   ├── UserCenterPage.tsx
    │   │   ├── UserCouponsPage.tsx
    │   │   ├── UserAftersalesPage.tsx
    │   │   ├── UserInteractionsPage.tsx
    │   │   └── FlashSalePage.tsx
    │   └── admin/                  # 后台页面
    │       ├── AdminLayout.tsx
    │       ├── DashboardPage.tsx
    │       ├── goods/
    │       │   ├── GoodsListPage.tsx
    │       │   └── GoodsFormPage.tsx
    │       ├── categories/
    │       │   └── CategoryListPage.tsx
    │       ├── orders/
    │       │   ├── OrderListPage.tsx
    │       │   └── OrderDetailPage.tsx
    │       ├── users/
    │       │   └── UserListPage.tsx
    │       ├── coupons/
    │       │   └── CouponListPage.tsx
    │       ├── flashsales/
    │       │   └── FlashSaleManagePage.tsx
    │       ├── aftersales/
    │       │   └── AftersaleListPage.tsx
    │       └── data/
    │           └── DataStatsPage.tsx
    └── utils/                      # 工具函数
        ├── format.ts
        └── constants.ts
```

---

## 3. 路由设计

```
/                          → MallLayout (商城壳)
├── /                      → 首页
├── /goods/:id             → 商品详情
├── /search                → 搜索结果
├── /cart                  → 购物车 (需登录)
├── /checkout              → 确认下单 (需登录)
├── /orders                → 我的订单 (需登录)
├── /orders/:id            → 订单详情 (需登录)
├── /user                  → 个人中心 (需登录)
├── /user/coupons          → 我的优惠券 (需登录)
├── /user/aftersales       → 我的售后 (需登录)
├── /user/interactions     → 我的收藏/评价 (需登录)
├── /flashsale             → 秒杀专场
└── /login                 → 登录注册页

/admin                    → AdminLayout (后台壳, 需 admin role)
├── /admin                 → 仪表盘
├── /admin/goods           → 商品管理
├── /admin/goods/create    → 新增商品
├── /admin/goods/:id/edit  → 编辑商品
├── /admin/categories      → 分类管理
├── /admin/orders          → 订单管理
├── /admin/orders/:id      → 订单详情
├── /admin/users           → 用户管理
├── /admin/coupons         → 优惠券管理
├── /admin/flashsales      → 秒杀活动管理
├── /admin/aftersales      → 售后审批
└── /admin/data            → 数据统计
```

### 3.1 路由守卫

- **AuthGuard**: 包裹需登录的商城路由，无 token 重定向到 `/login?redirect=xxx`
- **AdminGuard**: 包裹 `/admin/*`，检查 `role !== 'admin'` 重定向到 `/`
- **LoginPage**: 已登录用户自动跳转 (admin → `/admin`, user → `/`)

---

## 4. 状态管理

### 4.1 Zustand Stores (客户端全局状态)

| Store | 职责 |
|---|---|
| `authStore` | token, userInfo (id/name/avatar/sex/role), login/logout actions |
| `cartStore` | 未登录本地购物车缓存 (localStorage 持久化), 登录后合并到服务端 |
| `uiStore` | 侧栏折叠、全局 loading、主题 |

### 4.2 TanStack Query (服务端状态)

所有服务端数据 (商品、订单、优惠券、评论等) 均通过 TanStack Query 管理:
- `useQuery` 读取列表/详情
- `useMutation` 执行 CUD 操作, `onSuccess` 中 `invalidateQueries` 刷新
- 购物车数量、可用优惠券数设置合理 `staleTime`

---

## 5. API 层

### 5.1 axios 实例 (`api/client.ts`)

```
baseURL: "/v1"
请求拦截器: 从 authStore 读取 token, 注入 Authorization: Bearer xxx
响应拦截器:
  - 200: 返回 response.data
  - 400: message.error 表单校验错误
  - 401: 清 token, 跳 /login
  - 403: message.error "无权限"
  - 5xx: message.error + 可选重试
```

### 5.2 API 模块清单

| 模块 | 对应后端 proto service | 主要接口 |
|---|---|---|
| `auth.ts` | UserService | login, register, adminRegister, updatePassword, updateInfo, getUserInfo |
| `goods.ts` | GoodsService | createGoods, updateGoods, deleteGoods, getGoods, listGoods, CRUD 图片/分类 |
| `order.ts` | OrderService | createOrder, getOrder, listOrders, cancel, pay, payCallback, ship, receive |
| `cart.ts` | CartService | addItem, updateItem, deleteItem, getCart, selectAll, clearSelected |
| `coupon.ts` | CouponService + UserCouponService | 模板 CRUD, 领券, 验券, 列表, 统计 |
| `flashsale.ts` | FlashSaleService | getList, getDetail, createOrder, getResult |
| `search.ts` | SearchService | searchGoods |
| `interaction.ts` | InteractionService | toggle (点赞/收藏), 评论 CRUD |
| `aftersale.ts` | AftersaleService | 退款申请, 审批, 退货, 列表 |

每个函数导出为普通 async 函数:

```typescript
// api/goods.ts
export async function listGoods(params: ListGoodsParams): Promise<ListGoodsResult> {
  return client.get('/goods', { params })
}
```

### 5.3 类型定义

`types/` 目录下 TypeScript interface 手动对齐后端 proto message 定义, 保持字段名和语义一致。

---

## 6. 核心页面设计

### 6.1 布局壳

- **MallLayout**: 顶部 Header (Logo/搜索/导航/购物车图标/用户菜单) + 内容区 `<Outlet />` + Footer
- **AdminLayout**: 左侧 Sider (Ant Design Menu) + 顶部 Header (管理员信息/退出) + 内容区 `<Outlet />`
- **AuthLayout**: 纯内容居中, 无壳

### 6.2 商城首页

组件树: HeroBanner (轮播) → CategoryNav (分类图标) → FlashSaleTeaser → GoodsSection ×2 (热销/新品) → GoodsCard[] (图片/名称/价格/加购)

### 6.3 商品详情

ImageGallery (轮播) + GoodsInfo (名称/价格/库存) + ActionBar (数量/加购/立即购买) + GoodsTabs (详情富文本 | 评论列表+表单) + RecommendSection

### 6.4 购物车

Ant Design Table: 复选框/图片/名称/单价/数量调整/小计 → 底部 Bar: 全选/总价/结算按钮

### 6.5 下单

地址表单 + 订单商品清单 + 优惠券选择 + 价格汇总 (商品总额/优惠/实付) → 提交

### 6.6 管理后台典型页面 (商品管理为例)

SearchForm (关键词/分类) + Ant Design Table (分页/批量操作) + 新增/编辑 Drawer

---

## 7. 认证流程

```
登录 → 后端返回 { type, token, expire_in, role }
     → 存 token + userInfo 到 localStorage
     → authStore 更新状态
     → axios 拦截器自动注入 Authorization 头
     → 根据 role 跳转 (/admin 或 /)

退出 → 清 localStorage + authStore reset → 跳 /login

401 响应 → 拦截器自动清 token → 跳 /login
```

### 7.1 未登录购物车策略

- 未登录时加购写入 localStorage (`cartStore` 持久化)
- 登录后调用 `invalidateQueries({ queryKey: ['cart'] })` 触发服务端合并
- 登录时若 localStorage 有本地购物车数据, 批量调用 `addItem` 合并到服务端

---

## 8. 错误处理

| 层级 | 策略 |
|---|---|
| 全局 | `<ErrorBoundary>` 捕获渲染崩溃, 显示 fallback UI |
| HTTP | axios 响应拦截器按状态码统一处理 |
| 接口级 | TanStack Query `onError` 回调, 页面级错误展示 |
| 表单 | Ant Design Form 验证 + 服务端校验错误回填 |

---

## 9. 测试策略

| 范围 | 工具 | 优先级 |
|---|---|---|
| 关键组件 | Vitest + React Testing Library | 高 |
| Hooks | Vitest + renderHook | 高 |
| API 层 | Vitest + MSW | 中 |
| 认证流程 | 集成测试 | 高 |
| 购物车逻辑 | 单元 + 集成 | 高 |
| 下单流程 | E2E (Playwright) | 中 |

---

## 10. 构建与部署

```bash
pnpm build          # vite build → dist/
```

Nginx 配置要点:
- `/v1/*` → 反向代理到后端网关
- 静态资源 `/assets/*` 直接返回
- 其余路径 fallback 到 `index.html` (SPA 路由)

---

## 11. 开发阶段规划

| 阶段 | 范围 | 关键产出 |
|---|---|---|
| Phase 1: 基础框架 | Vite + Router + axios + Auth + 布局壳 | 登录注册可走通 |
| Phase 2: 商城核心 | 首页 + 商品详情 + 搜索 + 购物车 + 下单 | 用户可完成购买流程 |
| Phase 3: 商城辅助 | 个人中心 + 优惠券领取 + 秒杀 + 售后 + 评价 | 商城功能完整 |
| Phase 4: 管理后台 | 全部后台管理页面 | 管理员可运营 |
| Phase 5: 打磨 | 错误处理、加载态、空态、性能优化、测试 | 生产就绪 |
