# 电商系统前端实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 基于 Go-Kratos 微服务后端，构建单 Vite + React SPA 应用，同时承载商城前台（C 端用户）和管理后台（管理员），通过路由前缀 `/admin/*` 隔离。

**Architecture:** 领域驱动目录结构，React Router v7 路由隔离，Zustand 管理客户端状态，TanStack Query 管理服务端状态，axios + localStorage JWT 认证，Ant Design 5 统一 UI。

**Tech Stack:** React 19, TypeScript 5, Vite 6, Ant Design 5, React Router v7, Zustand, TanStack Query v5, axios, Vitest, React Testing Library, MSW, pnpm

## 全局约束

- 单 Vite SPA 项目，目录在 `shop/` 同级新建 `shop-frontend/`
- 包管理器使用 pnpm
- API base URL 统一为 `/v1`，开发环境通过 Vite proxy 转发
- TypeScript strict 模式
- 所有后端 proto message 对应的 TS interface 手动定义在 `types/` 目录
- 每个任务完成后 commit，message 格式 `feat(scope): description`

---

### Task 1: 项目脚手架

**Files:**
- Create: `shop-frontend/package.json`
- Create: `shop-frontend/index.html`
- Create: `shop-frontend/vite.config.ts`
- Create: `shop-frontend/tsconfig.json`
- Create: `shop-frontend/tsconfig.node.json`
- Create: `shop-frontend/src/main.tsx`
- Create: `shop-frontend/src/App.tsx`
- Create: `shop-frontend/src/vite-env.d.ts`

**Interfaces:**
- Produces: `App` 组件挂载点，空路由，Vite proxy `/v1` → `http://localhost:8000`

- [ ] **Step 1: 创建项目目录并初始化 package.json**

```bash
mkdir -p shop-frontend/src && cd shop-frontend
```

创建 `shop-frontend/package.json`:
```json
{
  "name": "shop-frontend",
  "private": true,
  "version": "0.1.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "tsc -b && vite build",
    "preview": "vite preview",
    "test": "vitest",
    "test:ui": "vitest --ui"
  },
  "dependencies": {
    "react": "^19.0.0",
    "react-dom": "^19.0.0"
  },
  "devDependencies": {
    "@types/react": "^19.0.0",
    "@types/react-dom": "^19.0.0",
    "@vitejs/plugin-react": "^4.3.0",
    "typescript": "^5.7.0",
    "vite": "^6.0.0",
    "vitest": "^3.0.0"
  }
}
```

- [ ] **Step 2: 安装依赖**

```bash
cd shop-frontend && pnpm install
```

- [ ] **Step 3: 创建 index.html**

```html
<!DOCTYPE html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="/vite.svg" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Shop</title>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
```

- [ ] **Step 4: 创建 vite.config.ts**

```typescript
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/v1': {
        target: 'http://localhost:8000',
        changeOrigin: true,
      },
    },
  },
})
```

- [ ] **Step 5: 创建 tsconfig.json**

```json
{
  "compilerOptions": {
    "target": "ES2020",
    "useDefineForClassFields": true,
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "skipLibCheck": true,
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "isolatedModules": true,
    "moduleDetection": "force",
    "noEmit": true,
    "jsx": "react-jsx",
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true,
    "paths": {
      "@/*": ["./src/*"]
    }
  },
  "include": ["src"],
  "references": [{ "path": "./tsconfig.node.json" }]
}
```

- [ ] **Step 6: 创建 tsconfig.node.json**

```json
{
  "compilerOptions": {
    "target": "ES2022",
    "lib": ["ES2023"],
    "module": "ESNext",
    "skipLibCheck": true,
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "isolatedModules": true,
    "moduleDetection": "force",
    "noEmit": true,
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true
  },
  "include": ["vite.config.ts"]
}
```

- [ ] **Step 7: 创建 src/vite-env.d.ts**

```typescript
/// <reference types="vite/client" />
```

- [ ] **Step 8: 创建 src/main.tsx**

```tsx
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import App from './App'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
```

- [ ] **Step 9: 创建 src/App.tsx**

```tsx
export default function App() {
  return <div>Hello Shop</div>
}
```

- [ ] **Step 10: 验证项目可启动**

```bash
cd shop-frontend && pnpm dev
```
Expected: 浏览器打开 `http://localhost:5173` 显示 "Hello Shop"

- [ ] **Step 11: Commit**

```bash
cd shop-frontend && git init && git add -A && git commit -m "feat(scaffold): init Vite + React + TS project"
```

---

### Task 2: 安装核心依赖

**Files:**
- Modify: `shop-frontend/package.json`

**Interfaces:**
- Produces: 所有核心依赖已安装（react-router, antd, zustand, @tanstack/react-query, axios, dayjs）

- [ ] **Step 1: 安装核心运行时依赖**

```bash
cd shop-frontend && pnpm add react-router-dom@^7.0.0 antd@^5.0.0 @ant-design/icons@^5.0.0 zustand@^5.0.0 @tanstack/react-query@^5.0.0 axios@^1.7.0 dayjs@^1.11.0
```

- [ ] **Step 2: 验证安装**

```bash
cd shop-frontend && node -e "require('react-router-dom'); require('antd'); require('zustand'); require('@tanstack/react-query'); require('axios'); require('dayjs'); console.log('All deps OK')"
```

- [ ] **Step 3: Commit**

```bash
cd shop-frontend && git add package.json pnpm-lock.yaml && git commit -m "feat(deps): add core dependencies (router, antd, zustand, react-query, axios)"
```

---



### Task 8: 路由基础 + 布局壳 + 守卫 + 登录页

**Files:**
- Create: `shop-frontend/src/components/AuthGuard.tsx`
- Create: `shop-frontend/src/components/AdminGuard.tsx`
- Create: `shop-frontend/src/components/ErrorBoundary.tsx`
- Create: `shop-frontend/src/pages/mall/MallLayout.tsx`
- Create: `shop-frontend/src/pages/admin/AdminLayout.tsx`
- Create: `shop-frontend/src/pages/auth/LoginPage.tsx`
- Create: `shop-frontend/src/utils/constants.ts`
- Modify: `shop-frontend/src/App.tsx`
- Modify: `shop-frontend/src/main.tsx`

**Interfaces:**
- Consumes: `stores/authStore.ts`, `api/auth.ts`
- Produces: 完整路由配置、三个布局壳、路由守卫、登录页

- [ ] **Step 1: 创建 utils/constants.ts**

```typescript
// 状态码 → 中文映射
export const ORDER_STATUS_MAP: Record<number, string> = {
  0: '未指定', 1: '待支付', 2: '已支付', 3: '已发货',
  4: '已收货', 5: '已完成', 6: '已取消', 7: '退款中',
}

export const PAY_TYPE_MAP: Record<number, string> = {
  0: '未指定', 1: '微信支付', 2: '支付宝', 3: '银联支付',
}

export const COUPON_TYPE_MAP: Record<number, string> = {
  0: '未指定', 1: '新人券', 2: '活动券', 3: '满减券', 4: '折扣券',
}

export const COUPON_STATUS_MAP: Record<number, string> = {
  0: '未指定', 1: '未使用', 2: '已使用', 3: '已过期',
}

export const REFUND_STATUS_MAP: Record<number, string> = {
  0: '待审批', 1: '已同意', 2: '已拒绝', 3: '买家已寄回', 4: '退款完成',
}
```

- [ ] **Step 2: 创建 components/AuthGuard.tsx**

```tsx
import { Navigate, useLocation } from 'react-router-dom'
import { useAuthStore } from '@/stores/authStore'

export default function AuthGuard({ children }: { children: React.ReactNode }) {
  const isLoggedIn = useAuthStore((s) => s.isLoggedIn)
  const location = useLocation()
  if (!isLoggedIn) {
    return <Navigate to={`/login?redirect=${encodeURIComponent(location.pathname)}`} replace />
  }
  return <>{children}</>
}
```

- [ ] **Step 3: 创建 components/AdminGuard.tsx**

```tsx
import { Navigate } from 'react-router-dom'
import { useAuthStore } from '@/stores/authStore'

export default function AdminGuard({ children }: { children: React.ReactNode }) {
  const isAdmin = useAuthStore((s) => s.isAdmin)
  if (!isAdmin) return <Navigate to="/" replace />
  return <>{children}</>
}
```

- [ ] **Step 4: 创建 components/ErrorBoundary.tsx**

```tsx
import { Component, type ReactNode } from 'react'
import { Button, Result } from 'antd'

interface Props { children: ReactNode }
interface State { hasError: boolean }

export default class ErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false }
  static getDerivedStateFromError(): State { return { hasError: true } }
  render() {
    if (this.state.hasError) {
      return (
        <Result
          status="error" title="页面出错了" subTitle="请刷新页面重试"
          extra={<Button type="primary" onClick={() => { this.setState({ hasError: false }); window.location.reload() }}>刷新页面</Button>}
        />
      )
    }
    return this.props.children
  }
}
```

- [ ] **Step 5: 创建 pages/mall/MallLayout.tsx**

```tsx
import { Outlet, Link, useNavigate } from 'react-router-dom'
import { Layout, Input, Badge, Dropdown, Avatar, Space } from 'antd'
import { ShoppingCartOutlined, UserOutlined } from '@ant-design/icons'
import { useAuthStore } from '@/stores/authStore'
import { useState } from 'react'

const { Header, Content, Footer } = Layout

export default function MallLayout() {
  const { isLoggedIn, userInfo, isAdmin, logout } = useAuthStore()
  const navigate = useNavigate()
  const [keyword, setKeyword] = useState('')

  const handleSearch = () => {
    if (keyword.trim()) {
      navigate(`/search?keyword=${encodeURIComponent(keyword.trim())}`)
    }
  }

  const userMenuItems = [
    { key: 'center', label: '个人中心', onClick: () => navigate('/user') },
    { key: 'orders', label: '我的订单', onClick: () => navigate('/orders') },
    ...(isAdmin ? [{ key: 'admin', label: '管理后台', onClick: () => navigate('/admin') }] : []),
    { type: 'divider' as const },
    { key: 'logout', label: '退出登录', onClick: logout },
  ]

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header style={{ display: 'flex', alignItems: 'center', background: '#fff', borderBottom: '1px solid #f0f0f0', padding: '0 50px' }}>
        <Link to="/" style={{ fontSize: 20, fontWeight: 700, marginRight: 40, color: '#1677ff' }}>Shop</Link>
        <Input.Search
          placeholder="搜索商品" value={keyword}
          onChange={(e) => setKeyword(e.target.value)} onSearch={handleSearch}
          style={{ maxWidth: 400 }}
        />
        <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 24 }}>
          <Badge count={0}>
            <ShoppingCartOutlined style={{ fontSize: 22, cursor: 'pointer' }} onClick={() => navigate('/cart')} />
          </Badge>
          {isLoggedIn ? (
            <Dropdown menu={{ items: userMenuItems }}>
              <Space style={{ cursor: 'pointer' }}>
                <Avatar size="small" src={userInfo?.avatar} icon={<UserOutlined />} />
                <span>{userInfo?.name}</span>
              </Space>
            </Dropdown>
          ) : (
            <a onClick={() => navigate('/login')}>登录</a>
          )}
        </div>
      </Header>
      <Content style={{ padding: '24px 50px' }}>
        <Outlet />
      </Content>
      <Footer style={{ textAlign: 'center', color: '#999' }}>
        Shop &copy;{new Date().getFullYear()} — 电商平台
      </Footer>
    </Layout>
  )
}
```

- [ ] **Step 6: 创建 pages/admin/AdminLayout.tsx**

```tsx
import { Outlet, useNavigate, useLocation } from 'react-router-dom'
import { Layout, Menu, Button, theme } from 'antd'
import {
  DashboardOutlined, ShoppingOutlined, OrderedListOutlined,
  UserOutlined, GiftOutlined, ThunderboltOutlined,
  ToolOutlined, BarChartOutlined, AppstoreOutlined,
} from '@ant-design/icons'
import { useAuthStore } from '@/stores/authStore'

const { Header, Sider, Content } = Layout

const menuItems = [
  { key: '/admin', icon: <DashboardOutlined />, label: '仪表盘' },
  { key: '/admin/goods', icon: <ShoppingOutlined />, label: '商品管理' },
  { key: '/admin/categories', icon: <AppstoreOutlined />, label: '分类管理' },
  { key: '/admin/orders', icon: <OrderedListOutlined />, label: '订单管理' },
  { key: '/admin/users', icon: <UserOutlined />, label: '用户管理' },
  { key: '/admin/coupons', icon: <GiftOutlined />, label: '优惠券管理' },
  { key: '/admin/flashsales', icon: <ThunderboltOutlined />, label: '秒杀活动' },
  { key: '/admin/aftersales', icon: <ToolOutlined />, label: '售后审批' },
  { key: '/admin/data', icon: <BarChartOutlined />, label: '数据统计' },
]

export default function AdminLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const { userInfo, logout } = useAuthStore()
  const { token: { colorBgContainer } } = theme.useToken()

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider width={220} style={{ background: colorBgContainer }}>
        <div style={{ height: 64, display: 'flex', alignItems: 'center', justifyContent: 'center', fontWeight: 700, fontSize: 18, borderBottom: '1px solid #f0f0f0' }}>
          管理后台
        </div>
        <Menu mode="inline" selectedKeys={[location.pathname]} items={menuItems}
          onClick={({ key }) => navigate(key)} style={{ borderRight: 0 }} />
      </Sider>
      <Layout>
        <Header style={{ background: colorBgContainer, display: 'flex', alignItems: 'center', justifyContent: 'flex-end', padding: '0 24px', borderBottom: '1px solid #f0f0f0' }}>
          <span style={{ marginRight: 16 }}>{userInfo?.name}</span>
          <Button onClick={() => { logout(); navigate('/login') }}>退出</Button>
        </Header>
        <Content style={{ margin: 24, padding: 24, background: colorBgContainer, borderRadius: 8 }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  )
}
```

- [ ] **Step 7: 创建 pages/auth/LoginPage.tsx**

```tsx
import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { Card, Form, Input, Button, Tabs, Radio, message } from 'antd'
import { UserOutlined, LockOutlined } from '@ant-design/icons'
import { useAuthStore } from '@/stores/authStore'
import { login, register, adminRegister } from '@/api/auth'
import type { LoginReq, UserRegisterReq, AdminRegisterReq } from '@/types'

export default function LoginPage() {
  const [tab, setTab] = useState<'login' | 'register'>('login')
  const [role, setRole] = useState<'user' | 'admin'>('user')
  const [loading, setLoading] = useState(false)
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const authLogin = useAuthStore((s) => s.login)
  const isLoggedIn = useAuthStore((s) => s.isLoggedIn)
  const isAdmin = useAuthStore((s) => s.isAdmin)

  if (isLoggedIn) {
    navigate(isAdmin ? '/admin' : '/', { replace: true })
    return null
  }

  const handleLogin = async (values: LoginReq) => {
    setLoading(true)
    try {
      const res = await login(values)
      authLogin(res.token, { id: 0, name: values.name, avatar: '', sex: 0, role: res.role })
      message.success('登录成功')
      const redirect = searchParams.get('redirect') || (res.role === 'admin' ? '/admin' : '/')
      navigate(redirect, { replace: true })
    } finally { setLoading(false) }
  }

  const handleRegister = async (values: UserRegisterReq & { secret_answer: string }) => {
    setLoading(true)
    try {
      if (role === 'admin') {
        await adminRegister({ ...values, role: 'admin' } as AdminRegisterReq)
      } else {
        await register(values)
      }
      message.success('注册成功，请登录')
      setTab('login')
    } finally { setLoading(false) }
  }

  return (
    <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: '100vh', background: '#f5f5f5' }}>
      <Card style={{ width: 400 }}>
        <Tabs activeKey={tab} onChange={(k) => setTab(k as 'login' | 'register')} centered>
          <Tabs.TabPane tab="登录" key="login">
            <Form onFinish={handleLogin} size="large">
              <Form.Item name="name" rules={[{ required: true, min: 3, message: '用户名至少3位' }]}>
                <Input prefix={<UserOutlined />} placeholder="用户名" />
              </Form.Item>
              <Form.Item name="password" rules={[{ required: true, min: 6, message: '密码至少6位' }]}>
                <Input.Password prefix={<LockOutlined />} placeholder="密码" />
              </Form.Item>
              <Form.Item>
                <Button type="primary" htmlType="submit" loading={loading} block>登录</Button>
              </Form.Item>
            </Form>
          </Tabs.TabPane>
          <Tabs.TabPane tab="注册" key="register">
            <Form onFinish={handleRegister} size="large">
              <Form.Item name="name" rules={[{ required: true, min: 3, message: '用户名至少3位' }]}>
                <Input prefix={<UserOutlined />} placeholder="用户名" />
              </Form.Item>
              <Form.Item name="password" rules={[{ required: true, min: 6, message: '密码至少6位' }]}>
                <Input.Password prefix={<LockOutlined />} placeholder="密码" />
              </Form.Item>
              <Form.Item name="secret_answer" rules={[{ required: true, min: 1, message: '请输入密保答案' }]}>
                <Input placeholder="密保答案" />
              </Form.Item>
              <Form.Item name="sex" initialValue={1}>
                <Radio.Group><Radio value={1}>男</Radio><Radio value={0}>女</Radio></Radio.Group>
              </Form.Item>
              <Form.Item label="角色">
                <Radio.Group value={role} onChange={(e) => setRole(e.target.value)}>
                  <Radio.Button value="user">普通用户</Radio.Button>
                  <Radio.Button value="admin">管理员</Radio.Button>
                </Radio.Group>
              </Form.Item>
              <Form.Item>
                <Button type="primary" htmlType="submit" loading={loading} block>注册</Button>
              </Form.Item>
            </Form>
          </Tabs.TabPane>
        </Tabs>
      </Card>
    </div>
  )
}
```

- [ ] **Step 8: 更新 App.tsx — 完整路由配置**

```tsx
import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ConfigProvider } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { useEffect } from 'react'
import { useAuthStore } from '@/stores/authStore'
import ErrorBoundary from '@/components/ErrorBoundary'
import AuthGuard from '@/components/AuthGuard'
import AdminGuard from '@/components/AdminGuard'
import MallLayout from '@/pages/mall/MallLayout'
import AdminLayout from '@/pages/admin/AdminLayout'
import LoginPage from '@/pages/auth/LoginPage'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: { retry: 1, staleTime: 30_000, refetchOnWindowFocus: false },
  },
})

function AuthInit({ children }: { children: React.ReactNode }) {
  const loadFromStorage = useAuthStore((s) => s.loadFromStorage)
  useEffect(() => { loadFromStorage() }, [loadFromStorage])
  return <>{children}</>
}

// 占位页面 — 后续 Task 逐个替换
function Placeholder({ title }: { title: string }) {
  return <div style={{ textAlign: 'center', padding: 80, color: '#999' }}>{title} — 即将开发</div>
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <ConfigProvider locale={zhCN}>
        <ErrorBoundary>
          <BrowserRouter>
            <AuthInit>
              <Routes>
                {/* 商城路由 */}
                <Route path="/login" element={<LoginPage />} />
                <Route element={<MallLayout />}>
                  <Route index element={<Placeholder title="首页" />} />
                  <Route path="goods/:id" element={<Placeholder title="商品详情" />} />
                  <Route path="search" element={<Placeholder title="搜索" />} />
                  <Route path="flashsale" element={<Placeholder title="秒杀专场" />} />
                  <Route path="cart" element={<AuthGuard><Placeholder title="购物车" /></AuthGuard>} />
                  <Route path="checkout" element={<AuthGuard><Placeholder title="确认下单" /></AuthGuard>} />
                  <Route path="orders" element={<AuthGuard><Placeholder title="我的订单" /></AuthGuard>} />
                  <Route path="orders/:id" element={<AuthGuard><Placeholder title="订单详情" /></AuthGuard>} />
                  <Route path="user" element={<AuthGuard><Placeholder title="个人中心" /></AuthGuard>} />
                  <Route path="user/coupons" element={<AuthGuard><Placeholder title="我的优惠券" /></AuthGuard>} />
                  <Route path="user/aftersales" element={<AuthGuard><Placeholder title="我的售后" /></AuthGuard>} />
                  <Route path="user/interactions" element={<AuthGuard><Placeholder title="我的收藏/评价" /></AuthGuard>} />
                </Route>
                {/* 后台路由 */}
                <Route path="/admin" element={<AdminGuard><AdminLayout /></AdminGuard>}>
                  <Route index element={<Placeholder title="仪表盘" />} />
                  <Route path="goods" element={<Placeholder title="商品管理" />} />
                  <Route path="goods/create" element={<Placeholder title="新增商品" />} />
                  <Route path="goods/:id/edit" element={<Placeholder title="编辑商品" />} />
                  <Route path="categories" element={<Placeholder title="分类管理" />} />
                  <Route path="orders" element={<Placeholder title="订单管理" />} />
                  <Route path="orders/:id" element={<Placeholder title="订单详情" />} />
                  <Route path="users" element={<Placeholder title="用户管理" />} />
                  <Route path="coupons" element={<Placeholder title="优惠券管理" />} />
                  <Route path="flashsales" element={<Placeholder title="秒杀活动" />} />
                  <Route path="aftersales" element={<Placeholder title="售后审批" />} />
                  <Route path="data" element={<Placeholder title="数据统计" />} />
                </Route>
              </Routes>
            </AuthInit>
          </BrowserRouter>
        </ErrorBoundary>
      </ConfigProvider>
    </QueryClientProvider>
  )
}
```

- [ ] **Step 9: 更新 main.tsx — 引入 Ant Design 样式**

```tsx
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import App from './App'
import 'antd/dist/reset.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
```

- [ ] **Step 10: 验证路由可正常切换**

```bash
cd shop-frontend && pnpm dev
```
Expected: `/` 显示占位页面，`/login` 显示登录表单，`/admin` 无 admin 权限重定向到 `/`

- [ ] **Step 11: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(router): add router config, layouts, guards, login page"
```

---

### Task 9: 商城首页

**Files:**
- Create: `shop-frontend/src/pages/mall/HomePage.tsx`
- Create: `shop-frontend/src/components/GoodsCard.tsx`
- Modify: `shop-frontend/src/App.tsx` (替换首页 Placeholder)

**Interfaces:**
- Consumes: `api/goods.ts` 的 `listGoods`, `getAllCategories`
- Produces: 首页页面

- [ ] **Step 1: 创建 components/GoodsCard.tsx**

```tsx
import { Card } from 'antd'
import { useNavigate } from 'react-router-dom'
import type { GoodsInfo } from '@/types'

export default function GoodsCard({ goods }: { goods: GoodsInfo }) {
  const navigate = useNavigate()
  return (
    <Card
      hoverable
      cover={<img alt={goods.name} src={goods.cover_image || '/placeholder.png'} style={{ height: 200, objectFit: 'cover' }} />}
      onClick={() => navigate(`/goods/${goods.id}`)}
    >
      <Card.Meta
        title={goods.name}
        description={
          <div>
            <span style={{ color: '#ff4d4f', fontSize: 18, fontWeight: 600 }}>&yen;{(goods.price / 100).toFixed(2)}</span>
            <span style={{ marginLeft: 8, color: '#999', fontSize: 12 }}>已售 {goods.sale}</span>
          </div>
        }
      />
    </Card>
  )
}
```

- [ ] **Step 2: 创建 pages/mall/HomePage.tsx**

```tsx
import { useQuery } from '@tanstack/react-query'
import { Row, Col, Carousel, Card, Spin, Typography } from 'antd'
import { listGoods, getAllCategories } from '@/api/goods'
import GoodsCard from '@/components/GoodsCard'
import { useNavigate } from 'react-router-dom'

const { Title } = Typography

const banners = [
  { id: 1, color: '#1677ff', title: '新品上市', desc: '限时特惠' },
  { id: 2, color: '#52c41a', title: '秒杀专场', desc: '手慢无' },
  { id: 3, color: '#ff4d4f', title: '热销排行', desc: '大家都在买' },
]

export default function HomePage() {
  const navigate = useNavigate()
  const { data: goodsData, isLoading } = useQuery({
    queryKey: ['goods', { page: 1, page_size: 12, sort: 'sale_desc' }],
    queryFn: () => listGoods({ page: 1, page_size: 12, sort: 'sale_desc' }),
  })

  const { data: catData } = useQuery({
    queryKey: ['categories', 'all'],
    queryFn: getAllCategories,
  })

  return (
    <div>
      <Carousel autoplay style={{ marginBottom: 24 }}>
        {banners.map((b) => (
          <div key={b.id}>
            <div style={{ height: 300, background: b.color, display: 'flex', flexDirection: 'column', justifyContent: 'center', alignItems: 'center', color: '#fff' }}>
              <h1 style={{ fontSize: 48, margin: 0 }}>{b.title}</h1>
              <p style={{ fontSize: 20 }}>{b.desc}</p>
            </div>
          </div>
        ))}
      </Carousel>

      {catData?.items && catData.items.length > 0 && (
        <Card style={{ marginBottom: 24 }}>
          <Row gutter={[16, 16]} justify="center">
            {catData.items.filter(c => c.level === 1).map((cat) => (
              <Col key={cat.id} style={{ textAlign: 'center', cursor: 'pointer' }} onClick={() => navigate(`/search?category_id=${cat.id}`)}>
                <div style={{ width: 80, height: 80, borderRadius: 8, background: '#f0f0f0', display: 'flex', alignItems: 'center', justifyContent: 'center', margin: '0 auto 8px', fontSize: 28 }}>
                  {cat.icon_url ? <img src={cat.icon_url} alt={cat.name} style={{ width: 48, height: 48 }} /> : cat.name[0]}
                </div>
                <span>{cat.name}</span>
              </Col>
            ))}
          </Row>
        </Card>
      )}

      <Title level={3}>热销商品</Title>
      {isLoading ? (
        <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>
      ) : (
        <Row gutter={[16, 16]}>
          {goodsData?.items.map((goods) => (
            <Col key={goods.id} xs={12} sm={8} md={6}>
              <GoodsCard goods={goods} />
            </Col>
          ))}
        </Row>
      )}
    </div>
  )
}
```

- [ ] **Step 3: 更新 App.tsx 中首页路由**

Replace:
```tsx
<Route index element={<Placeholder title="首页" />} />
```
With:
```tsx
import HomePage from '@/pages/mall/HomePage'
// ...
<Route index element={<HomePage />} />
```

- [ ] **Step 4: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(mall): add homepage with banners, categories, goods list"
```

---

### Task 10: 商品详情 + 搜索页

**Files:**
- Create: `shop-frontend/src/pages/mall/GoodsDetailPage.tsx`
- Create: `shop-frontend/src/pages/mall/SearchPage.tsx`
- Modify: `shop-frontend/src/App.tsx` (替换商品详情和搜索的 Placeholder)

**Interfaces:**
- Consumes: `api/goods.ts` 的 `getGoods`, `api/search.ts` 的 `searchGoods`, `api/interaction.ts` 的 `listComments`, `createComment`
- Produces: 商品详情页、搜索结果页

- [ ] **Step 1: 创建 pages/mall/GoodsDetailPage.tsx**

```tsx
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Row, Col, Image, Typography, Button, InputNumber, message, Tabs, List, Form, Input, Spin } from 'antd'
import { ShoppingCartOutlined, ThunderboltOutlined } from '@ant-design/icons'
import { useState } from 'react'
import { getGoods } from '@/api/goods'
import { addItem } from '@/api/cart'
import { listComments, createComment } from '@/api/interaction'
import { useAuthStore } from '@/stores/authStore'

const { Title, Text } = Typography

export default function GoodsDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const userInfo = useAuthStore((s) => s.userInfo)
  const isLoggedIn = useAuthStore((s) => s.isLoggedIn)
  const [count, setCount] = useState(1)

  const { data, isLoading } = useQuery({
    queryKey: ['goods', id],
    queryFn: () => getGoods({ id: Number(id) }),
    enabled: !!id,
  })

  const { data: commentData } = useQuery({
    queryKey: ['comments', id],
    queryFn: () => listComments({ obj_id: Number(id), obj_type: 1, page: 1, page_size: 20 }),
    enabled: !!id,
  })

  const addCartMutation = useMutation({
    mutationFn: () => addItem({
      goods_id: Number(id), sku_id: 0, count,
      goods_name: data?.goods.name || '', goods_image: data?.goods.cover_image || '',
      price: data?.goods.price || 0, user_id: userInfo?.id || 0,
    }),
    onSuccess: () => { message.success('已加入购物车'); queryClient.invalidateQueries({ queryKey: ['cart'] }) },
  })

  const commentMutation = useMutation({
    mutationFn: (values: { content: string }) => createComment({ obj_id: Number(id), obj_type: 1, content: values.content, parent_id: 0 }),
    onSuccess: () => { message.success('评论成功'); queryClient.invalidateQueries({ queryKey: ['comments', id] }) },
  })

  if (isLoading) return <div style={{ textAlign: 'center', padding: 100 }}><Spin size="large" /></div>
  if (!data?.goods) return <div style={{ textAlign: 'center', padding: 100 }}>商品不存在</div>

  const goods = data.goods

  return (
    <div>
      <Row gutter={[32, 32]}>
        <Col xs={24} md={10}>
          <Image src={goods.cover_image || '/placeholder.png'} alt={goods.name} style={{ width: '100%', borderRadius: 8 }} />
        </Col>
        <Col xs={24} md={14}>
          <Title level={3}>{goods.name}</Title>
          <div style={{ margin: '16px 0' }}>
            <Text style={{ color: '#ff4d4f', fontSize: 28, fontWeight: 700 }}>&yen;{(goods.price / 100).toFixed(2)}</Text>
            <Text delete style={{ marginLeft: 12, color: '#999' }}>&yen;{((goods.price * 1.2) / 100).toFixed(2)}</Text>
          </div>
          <div style={{ margin: '16px 0', color: '#666' }}>库存: {goods.stock} | 销量: {goods.sale} | 品牌: {goods.brand}</div>
          <div style={{ margin: '24px 0', display: 'flex', alignItems: 'center', gap: 12 }}>
            <span>数量:</span>
            <InputNumber min={1} max={goods.stock} value={count} onChange={(v) => setCount(v || 1)} />
          </div>
          <div style={{ display: 'flex', gap: 12 }}>
            <Button type="primary" icon={<ShoppingCartOutlined />} size="large"
              loading={addCartMutation.isPending}
              onClick={() => {
                if (!isLoggedIn) { navigate('/login'); return }
                addCartMutation.mutate()
              }}>
              加入购物车
            </Button>
            <Button danger icon={<ThunderboltOutlined />} size="large"
              onClick={() => {
                if (!isLoggedIn) { navigate('/login'); return }
                navigate(`/checkout?goods_id=${id}&count=${count}`)
              }}>
              立即购买
            </Button>
          </div>
        </Col>
      </Row>

      <Tabs defaultActiveKey="detail" style={{ marginTop: 32 }} items={[
        {
          key: 'detail',
          label: '商品详情',
          children: <div style={{ padding: 24, whiteSpace: 'pre-wrap' }}>{goods.detail_info || '暂无详情'}</div>,
        },
        {
          key: 'comments',
          label: `评价 (${commentData?.total || 0})`,
          children: (
            <div>
              {isLoggedIn && (
                <Form onFinish={(values) => commentMutation.mutate(values)} style={{ marginBottom: 24 }}>
                  <Form.Item name="content" rules={[{ required: true, message: '请输入评论内容' }]}>
                    <Input.TextArea rows={3} placeholder="写评价..." />
                  </Form.Item>
                  <Form.Item>
                    <Button type="primary" htmlType="submit" loading={commentMutation.isPending}>发表评价</Button>
                  </Form.Item>
                </Form>
              )}
              <List
                dataSource={commentData?.items || []}
                renderItem={(item) => (
                  <List.Item>
                    <List.Item.Meta
                      avatar={item.user_avatar || undefined}
                      title={<span>{item.user_name} <span style={{ color: '#999', fontSize: 12, marginLeft: 8 }}>{new Date(item.created_at).toLocaleDateString()}</span></span>}
                      description={item.content}
                    />
                  </List.Item>
                )}
                locale={{ emptyText: '暂无评价' }}
              />
            </div>
          ),
        },
      ]} />
    </div>
  )
}
```

- [ ] **Step 2: 创建 pages/mall/SearchPage.tsx**

```tsx
import { useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Row, Col, Empty, Spin, Pagination } from 'antd'
import { searchGoods } from '@/api/search'
import GoodsCard from '@/components/GoodsCard'
import { useState } from 'react'

export default function SearchPage() {
  const [searchParams] = useSearchParams()
  const keyword = searchParams.get('keyword') || ''
  const categoryId = searchParams.get('category_id')
  const [page, setPage] = useState(1)
  const pageSize = 20

  const { data, isLoading } = useQuery({
    queryKey: ['search', keyword, categoryId, page],
    queryFn: () => searchGoods({
      keyword, page, page_size: pageSize,
      ...(categoryId ? { category_id: Number(categoryId) } : {}),
    }),
    enabled: !!keyword || !!categoryId,
  })

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>搜索结果: {keyword}</h2>
      {isLoading ? (
        <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>
      ) : !data || data.items.length === 0 ? (
        <Empty description="未找到相关商品" />
      ) : (
        <>
          <Row gutter={[16, 16]}>
            {data.items.map((goods) => (
              <Col key={goods.id} xs={12} sm={8} md={6}>
                <GoodsCard goods={goods} />
              </Col>
            ))}
          </Row>
          <div style={{ textAlign: 'center', marginTop: 24 }}>
            <Pagination current={page} pageSize={pageSize} total={data.total} onChange={setPage} />
          </div>
        </>
      )}
    </div>
  )
}
```

- [ ] **Step 3: 更新 App.tsx 路由引用**

Replace the two placeholders:
```tsx
<Route path="goods/:id" element={<Placeholder title="商品详情" />} />
<Route path="search" element={<Placeholder title="搜索" />} />
```
With:
```tsx
import GoodsDetailPage from '@/pages/mall/GoodsDetailPage'
import SearchPage from '@/pages/mall/SearchPage'
// ...
<Route path="goods/:id" element={<GoodsDetailPage />} />
<Route path="search" element={<SearchPage />} />
```

- [ ] **Step 4: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(mall): add goods detail and search pages"
```

---

### Task 11: 购物车 + 下单 + 订单列表/详情页

**Files:**
- Create: `shop-frontend/src/pages/mall/CartPage.tsx`
- Create: `shop-frontend/src/pages/mall/CheckoutPage.tsx`
- Create: `shop-frontend/src/pages/mall/OrderListPage.tsx`
- Create: `shop-frontend/src/pages/mall/OrderDetailPage.tsx`
- Modify: `shop-frontend/src/App.tsx` (替换 Placeholder)

- [ ] **Step 1: 创建 pages/mall/CartPage.tsx**

```tsx
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Table, Button, InputNumber, Checkbox, Card, Popconfirm, Empty, Spin } from 'antd'
import { useNavigate } from 'react-router-dom'
import { getCart, updateItem, deleteItem, selectAll, clearSelected } from '@/api/cart'
import { useAuthStore } from '@/stores/authStore'

export default function CartPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const userInfo = useAuthStore((s) => s.userInfo)

  const { data, isLoading } = useQuery({
    queryKey: ['cart', userInfo?.id],
    queryFn: () => getCart({ user_id: userInfo!.id }),
    enabled: !!userInfo?.id,
  })

  const updateMutation = useMutation({
    mutationFn: updateItem,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['cart', userInfo?.id] }),
  })

  const deleteMutation = useMutation({
    mutationFn: deleteItem,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['cart', userInfo?.id] }),
  })

  const selectAllMutation = useMutation({
    mutationFn: selectAll,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['cart', userInfo?.id] }),
  })

  const allSelected = data?.items.length ? data.items.every((i) => i.selected) : false

  if (isLoading) return <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>

  if (!data?.items.length) return <Empty description="购物车是空的" />

  const columns = [
    {
      title: <Checkbox checked={allSelected} onChange={(e) => selectAllMutation.mutate({ user_id: userInfo!.id, selected: e.target.checked })} />,
      dataIndex: 'selected',
      key: 'selected',
      width: 50,
      render: (_: boolean, record: { id: number; selected: boolean }) => (
        <Checkbox checked={record.selected} onChange={(e) => updateMutation.mutate({ id: record.id, count: 0, selected: e.target.checked })} />
      ),
    },
    {
      title: '商品',
      key: 'goods',
      render: (_: unknown, record: { goods_image: string; goods_name: string }) => (
        <div style={{ display: 'flex', gap: 12, alignItems: 'center' }}>
          <img src={record.goods_image || '/placeholder.png'} alt="" style={{ width: 80, height: 80, objectFit: 'cover', borderRadius: 4 }} />
          <span>{record.goods_name}</span>
        </div>
      ),
    },
    {
      title: '单价',
      dataIndex: 'price',
      key: 'price',
      render: (p: number) => <span style={{ color: '#ff4d4f' }}>&yen;{(p / 100).toFixed(2)}</span>,
    },
    {
      title: '数量',
      dataIndex: 'count',
      key: 'count',
      render: (c: number, record: { id: number }) => (
        <InputNumber min={1} value={c} onChange={(v) => updateMutation.mutate({ id: record.id, count: v || 1, selected: false })} />
      ),
    },
    {
      title: '小计',
      key: 'subtotal',
      render: (_: unknown, record: { price: number; count: number }) => (
        <span style={{ color: '#ff4d4f', fontWeight: 600 }}>&yen;{((record.price * record.count) / 100).toFixed(2)}</span>
      ),
    },
    {
      title: '操作',
      key: 'action',
      render: (_: unknown, record: { id: number }) => (
        <Popconfirm title="确定删除？" onConfirm={() => deleteMutation.mutate({ id: record.id })}>
          <a>删除</a>
        </Popconfirm>
      ),
    },
  ]

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>购物车</h2>
      <Table columns={columns} dataSource={data.items} rowKey="id" pagination={false} />
      <Card style={{ marginTop: 16, textAlign: 'right' }}>
        <span style={{ marginRight: 24 }}>
          已选 <strong>{data.selected_count}</strong> 种商品，
          合计: <span style={{ color: '#ff4d4f', fontSize: 24, fontWeight: 700 }}>&yen;{(data.total_price / 100).toFixed(2)}</span>
        </span>
        <Button type="primary" size="large" disabled={data.selected_count === 0} onClick={() => navigate('/checkout')}>去结算</Button>
      </Card>
    </div>
  )
}
```

- [ ] **Step 2: 创建 pages/mall/CheckoutPage.tsx**

```tsx
import { useQuery, useMutation } from '@tanstack/react-query'
import { Form, Input, Button, Card, List, message, Result, Select } from 'antd'
import { useNavigate } from 'react-router-dom'
import { getCart, clearSelected } from '@/api/cart'
import { createOrder } from '@/api/order'
import { useAuthStore } from '@/stores/authStore'
import { useState } from 'react'

export default function CheckoutPage() {
  const navigate = useNavigate()
  const userInfo = useAuthStore((s) => s.userInfo)
  const [form] = Form.useForm()
  const [success, setSuccess] = useState<{ id: number; orderNo: string } | null>(null)

  const { data: cartData } = useQuery({
    queryKey: ['cart', userInfo?.id],
    queryFn: () => getCart({ user_id: userInfo!.id }),
    enabled: !!userInfo?.id,
  })

  const selectedItems = cartData?.items.filter((i) => i.selected) || []

  const orderMutation = useMutation({
    mutationFn: createOrder,
    onSuccess: (res) => {
      setSuccess({ id: res.id, order_no: res.order_no })
      clearSelected({ user_id: userInfo!.id })
    },
    onError: () => message.error('下单失败'),
  })

  if (success) {
    return (
      <Result status="success" title="下单成功" subTitle={`订单号: ${success.orderNo}`}
        extra={[
          <Button type="primary" key="view" onClick={() => navigate(`/orders/${success.id}`)}>查看订单</Button>,
          <Button key="home" onClick={() => navigate('/')}>继续购物</Button>,
        ]}
      />
    )
  }

  const totalPrice = selectedItems.reduce((sum, i) => sum + i.price * i.count, 0)

  return (
    <div style={{ maxWidth: 800, margin: '0 auto' }}>
      <h2 style={{ marginBottom: 24 }}>确认订单</h2>
      <Card title="收货地址" style={{ marginBottom: 24 }}>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="收货人" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="phone" label="联系电话" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="address" label="收货地址" rules={[{ required: true }]}>
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
      </Card>

      <Card title="商品清单" style={{ marginBottom: 24 }}>
        <List dataSource={selectedItems} renderItem={(item) => (
          <List.Item>
            <div style={{ display: 'flex', gap: 12, alignItems: 'center', width: '100%' }}>
              <img src={item.goods_image || '/placeholder.png'} alt="" style={{ width: 60, height: 60, objectFit: 'cover', borderRadius: 4 }} />
              <span style={{ flex: 1 }}>{item.goods_name}</span>
              <span style={{ marginRight: 16 }}>&yen;{(item.price / 100).toFixed(2)} &times; {item.count}</span>
              <span style={{ color: '#ff4d4f' }}>&yen;{((item.price * item.count) / 100).toFixed(2)}</span>
            </div>
          </List.Item>
        )} />
      </Card>

      <Card style={{ textAlign: 'right' }}>
        <div style={{ marginBottom: 16 }}>
          <span style={{ fontSize: 16 }}>应付金额: </span>
          <span style={{ color: '#ff4d4f', fontSize: 28, fontWeight: 700 }}>&yen;{(totalPrice / 100).toFixed(2)}</span>
        </div>
        <Select placeholder="选择优惠券(可选)" style={{ width: 200, marginRight: 12 }} options={[]} />
        <Button type="primary" size="large" loading={orderMutation.isPending} onClick={() => {
          form.validateFields().then((vals) => {
            orderMutation.mutate({
              price: totalPrice, coupon_price: 0, actual_price: totalPrice,
              consignee_name: vals.name, consignee_phone: vals.phone, consignee_address: vals.address,
              remark: '', items: selectedItems.map((i) => ({
                goods_id: i.goods_id, sku_id: i.sku_id, count: i.count,
                price: i.price, coupon_price: 0, actual_price: i.price,
                remark: '', goods_name: i.goods_name, goods_image: i.goods_image,
              })),
              user_id: userInfo!.id, user_coupon_id: 0,
            })
          })
        }}>提交订单</Button>
      </Card>
    </div>
  )
}
```

- [ ] **Step 3: 创建 pages/mall/OrderListPage.tsx**

```tsx
import { useQuery } from '@tanstack/react-query'
import { Table, Tag, Button, Space, Spin } from 'antd'
import { useNavigate } from 'react-router-dom'
import { listOrders, cancelOrder, receiveOrder } from '@/api/order'
import { useAuthStore } from '@/stores/authStore'
import { ORDER_STATUS_MAP } from '@/utils/constants'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { message } from 'antd'
import { useState } from 'react'

type FilterStatus = number | undefined

export default function OrderListPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const userInfo = useAuthStore((s) => s.userInfo)
  const [status, setStatus] = useState<FilterStatus>(undefined)
  const [page, setPage] = useState(1)

  const { data, isLoading } = useQuery({
    queryKey: ['orders', status, page],
    queryFn: () => listOrders({ user_id: userInfo!.id, page, page_size: 10, status: status as any }),
    enabled: !!userInfo?.id,
  })

  const cancelMutation = useMutation({
    mutationFn: cancelOrder,
    onSuccess: () => { message.success('已取消'); queryClient.invalidateQueries({ queryKey: ['orders'] }) },
  })

  const receiveMutation = useMutation({
    mutationFn: receiveOrder,
    onSuccess: () => { message.success('已确认收货'); queryClient.invalidateQueries({ queryKey: ['orders'] }) },
  })

  const columns = [
    { title: '订单号', dataIndex: 'number', key: 'number' },
    { title: '收货人', dataIndex: 'consignee_name', key: 'consignee_name' },
    { title: '金额', dataIndex: 'actual_price', key: 'actual_price', render: (p: number) => `¥${(p / 100).toFixed(2)}` },
    {
      title: '状态', dataIndex: 'status', key: 'status',
      render: (s: number) => {
        const colorMap: Record<number, string> = { 1: 'blue', 2: 'orange', 3: 'cyan', 4: 'green', 5: 'green', 6: 'default', 7: 'red' }
        return <Tag color={colorMap[s] || 'default'}>{ORDER_STATUS_MAP[s]}</Tag>
      },
    },
    { title: '时间', dataIndex: 'created_at', key: 'created_at', render: (t: number) => new Date(t).toLocaleDateString() },
    {
      title: '操作', key: 'action',
      render: (_: unknown, record: { id: number; status: number }) => (
        <Space>
          <a onClick={() => navigate(`/orders/${record.id}`)}>详情</a>
          {record.status === 1 && <a onClick={() => cancelMutation.mutate({ id: record.id, reason: '' })}>取消</a>}
          {record.status === 3 && <a onClick={() => receiveMutation.mutate({ id: record.id })}>确认收货</a>}
        </Space>
      ),
    },
  ]

  if (isLoading) return <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>我的订单</h2>
      <Table columns={columns} dataSource={data?.items || []} rowKey="id"
        pagination={{ current: page, total: data?.total || 0, onChange: setPage }} />
    </div>
  )
}
```

- [ ] **Step 4: 创建 pages/mall/OrderDetailPage.tsx**

```tsx
import { useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Card, Descriptions, Tag, List, Spin, Typography } from 'antd'
import { getOrder } from '@/api/order'
import { ORDER_STATUS_MAP, PAY_TYPE_MAP } from '@/utils/constants'

const { Title } = Typography

export default function OrderDetailPage() {
  const { id } = useParams<{ id: string }>()

  const { data, isLoading } = useQuery({
    queryKey: ['order', Number(id)],
    queryFn: () => getOrder({ id: Number(id) }),
    enabled: !!id,
  })

  if (isLoading) return <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>
  if (!data) return <div>订单不存在</div>

  const { order, goods } = data

  return (
    <div style={{ maxWidth: 800, margin: '0 auto' }}>
      <Title level={3}>订单详情 — {order.number}</Title>
      <Card style={{ marginBottom: 24 }}>
        <Descriptions column={2} size="small">
          <Descriptions.Item label="订单状态"><Tag>{ORDER_STATUS_MAP[order.status]}</Tag></Descriptions.Item>
          <Descriptions.Item label="支付方式">{PAY_TYPE_MAP[order.pay_type] || '未支付'}</Descriptions.Item>
          <Descriptions.Item label="收货人">{order.consignee_name}</Descriptions.Item>
          <Descriptions.Item label="联系电话">{order.consignee_phone}</Descriptions.Item>
          <Descriptions.Item label="收货地址" span={2}>{order.consignee_address}</Descriptions.Item>
          <Descriptions.Item label="商品总额">¥{(order.price / 100).toFixed(2)}</Descriptions.Item>
          <Descriptions.Item label="优惠金额">¥{(order.coupon_price / 100).toFixed(2)}</Descriptions.Item>
          <Descriptions.Item label="实付金额"><span style={{ color: '#ff4d4f', fontWeight: 700 }}>¥{(order.actual_price / 100).toFixed(2)}</span></Descriptions.Item>
          <Descriptions.Item label="创建时间">{new Date(order.created_at).toLocaleString()}</Descriptions.Item>
        </Descriptions>
      </Card>
      <Card title="商品清单">
        <List dataSource={goods} renderItem={(item) => (
          <List.Item>
            <div style={{ display: 'flex', gap: 12, alignItems: 'center', width: '100%' }}>
              <img src={item.goods_image || '/placeholder.png'} alt="" style={{ width: 60, height: 60, objectFit: 'cover', borderRadius: 4 }} />
              <span style={{ flex: 1 }}>{item.goods_name}</span>
              <span>¥{(item.price / 100).toFixed(2)} &times; {item.count}</span>
            </div>
          </List.Item>
        )} />
      </Card>
    </div>
  )
}
```

- [ ] **Step 5: 更新 App.tsx — 替换 cart/checkout/orders 路由**

```tsx
import CartPage from '@/pages/mall/CartPage'
import CheckoutPage from '@/pages/mall/CheckoutPage'
import OrderListPage from '@/pages/mall/OrderListPage'
import OrderDetailPage from '@/pages/mall/OrderDetailPage'

// Replace Placeholder wrappers:
<Route path="cart" element={<AuthGuard><CartPage /></AuthGuard>} />
<Route path="checkout" element={<AuthGuard><CheckoutPage /></AuthGuard>} />
<Route path="orders" element={<AuthGuard><OrderListPage /></AuthGuard>} />
<Route path="orders/:id" element={<AuthGuard><OrderDetailPage /></AuthGuard>} />
```

- [ ] **Step 6: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(mall): add cart, checkout, order list and detail pages"
```

---

### Task 12: 秒杀 + 个人中心 + 辅助页面

**Files:**
- Create: `shop-frontend/src/pages/mall/FlashSalePage.tsx`
- Create: `shop-frontend/src/pages/mall/UserCenterPage.tsx`
- Create: `shop-frontend/src/pages/mall/UserCouponsPage.tsx`
- Create: `shop-frontend/src/pages/mall/UserAftersalesPage.tsx`
- Create: `shop-frontend/src/pages/mall/UserInteractionsPage.tsx`
- Modify: `shop-frontend/src/App.tsx` (替换剩余商城 Placeholder)

- [ ] **Step 1: 创建 pages/mall/FlashSalePage.tsx**

```tsx
import { useQuery, useMutation } from '@tanstack/react-query'
import { Row, Col, Card, Button, message, Spin, Typography, CountdownProps, Statistic } from 'antd'
import { ThunderboltOutlined } from '@ant-design/icons'
import { getFlashSaleList, createFlashSaleOrder } from '@/api/flashsale'
import { useAuthStore } from '@/stores/authStore'
import { useNavigate } from 'react-router-dom'

const { Title, Text } = Typography

const { Countdown } = Statistic

export default function FlashSalePage() {
  const userInfo = useAuthStore((s) => s.userInfo)
  const isLoggedIn = useAuthStore((s) => s.isLoggedIn)
  const navigate = useNavigate()

  const { data, isLoading } = useQuery({
    queryKey: ['flashsale'],
    queryFn: () => getFlashSaleList({ activity_id: 0 }),
  })

  const orderMutation = useMutation({
    mutationFn: createFlashSaleOrder,
    onSuccess: (res) => {
      if (res.success) {
        message.success('抢购成功！')
        navigate(`/orders`)
      } else {
        message.warning(res.message)
      }
    },
    onError: () => message.error('抢购失败'),
  })

  if (isLoading) return <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>

  return (
    <div>
      <Title level={2}><ThunderboltOutlined style={{ color: '#ff4d4f' }} /> 秒杀专场</Title>
      <Row gutter={[16, 16]}>
        {data?.items.map((item) => (
          <Col key={item.goods_id} xs={24} sm={12} md={8}>
            <Card hoverable cover={<img alt={item.title} src={item.image_url || '/placeholder.png'} style={{ height: 200, objectFit: 'cover' }} />}>
              <Card.Meta
                title={item.title}
                description={
                  <div>
                    <div>
                      <Text delete style={{ fontSize: 14 }}>¥{(item.original_price / 100).toFixed(2)}</Text>
                      <Text style={{ color: '#ff4d4f', fontSize: 24, fontWeight: 700, marginLeft: 8 }}>¥{(item.sale_price / 100).toFixed(2)}</Text>
                    </div>
                    <div style={{ margin: '8px 0' }}>
                      <Text type="secondary">已抢 {item.total_stock - item.available_stock}/{item.total_stock}</Text>
                    </div>
                    {item.end_time > Date.now() ? (
                      <Countdown title="距离结束" value={item.end_time} format="HH:mm:ss" />
                    ) : (
                      <Text type="secondary">已结束</Text>
                    )}
                    <Button type="primary" danger block style={{ marginTop: 12 }}
                      disabled={item.available_stock === 0 || item.end_time <= Date.now()}
                      loading={orderMutation.isPending}
                      onClick={() => {
                        if (!isLoggedIn) { navigate('/login'); return }
                        orderMutation.mutate({ goods_id: item.goods_id, activity_id: item.activity_id, user_id: userInfo!.id, count: 1 })
                      }}>
                      立即抢购
                    </Button>
                  </div>
                }
              />
            </Card>
          </Col>
        ))}
      </Row>
    </div>
  )
}
```

- [ ] **Step 2: 创建 pages/mall/UserCenterPage.tsx**

```tsx
import { Card, Descriptions, Avatar, List } from 'antd'
import { UserOutlined, OrderedListOutlined, GiftOutlined, ToolOutlined, HeartOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { useAuthStore } from '@/stores/authStore'

export default function UserCenterPage() {
  const navigate = useNavigate()
  const userInfo = useAuthStore((s) => s.userInfo)

  const menus = [
    { icon: <OrderedListOutlined />, title: '我的订单', desc: '查看和管理订单', onClick: () => navigate('/orders') },
    { icon: <GiftOutlined />, title: '我的优惠券', desc: '查看已领取优惠券', onClick: () => navigate('/user/coupons') },
    { icon: <ToolOutlined />, title: '我的售后', desc: '退款/退货记录', onClick: () => navigate('/user/aftersales') },
    { icon: <HeartOutlined />, title: '我的收藏/评价', desc: '点赞和收藏', onClick: () => navigate('/user/interactions') },
  ]

  return (
    <div style={{ maxWidth: 800, margin: '0 auto' }}>
      <Card style={{ marginBottom: 24 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
          <Avatar size={64} src={userInfo?.avatar} icon={<UserOutlined />} />
          <div>
            <h3>{userInfo?.name}</h3>
            <span style={{ color: '#999' }}>角色: {userInfo?.role === 'admin' ? '管理员' : '普通用户'}</span>
          </div>
        </div>
      </Card>
      <Card title="快捷入口">
        <List dataSource={menus} renderItem={(item) => (
          <List.Item onClick={item.onClick} style={{ cursor: 'pointer' }}>
            <List.Item.Meta avatar={item.icon} title={item.title} description={item.desc} />
          </List.Item>
        )} />
      </Card>
    </div>
  )
}
```

- [ ] **Step 3: 创建 pages/mall/UserCouponsPage.tsx**

```tsx
import { useQuery } from '@tanstack/react-query'
import { List, Tag, Spin } from 'antd'
import { listUserCoupons } from '@/api/coupon'
import { useAuthStore } from '@/stores/authStore'
import { COUPON_STATUS_MAP } from '@/utils/constants'
import { CouponStatus } from '@/types'

export default function UserCouponsPage() {
  const userInfo = useAuthStore((s) => s.userInfo)

  const { data, isLoading } = useQuery({
    queryKey: ['userCoupons', userInfo?.id],
    queryFn: () => listUserCoupons({ user_id: userInfo!.id, page: 1, page_size: 50 }),
    enabled: !!userInfo?.id,
  })

  if (isLoading) return <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>

  const statusColorMap: Record<number, string> = { [CouponStatus.AVAILABLE]: 'green', [CouponStatus.USED]: 'default', [CouponStatus.EXPIRED]: 'red' }

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>我的优惠券</h2>
      <List dataSource={data?.items || []} renderItem={(item) => (
        <List.Item extra={<Tag color={statusColorMap[item.status]}>{COUPON_STATUS_MAP[item.status]}</Tag>}>
          <List.Item.Meta title={`优惠券 #${item.coupon_id}`} description={`过期时间: ${new Date(item.expire_at).toLocaleDateString()}`} />
        </List.Item>
      )} locale={{ emptyText: '暂无优惠券' }} />
    </div>
  )
}
```

- [ ] **Step 4: 创建 pages/mall/UserAftersalesPage.tsx**

```tsx
import { useQuery } from '@tanstack/react-query'
import { Table, Tag, Spin } from 'antd'
import { listRefunds } from '@/api/aftersale'
import { useAuthStore } from '@/stores/authStore'
import { REFUND_STATUS_MAP } from '@/utils/constants'
import { useState } from 'react'

export default function UserAftersalesPage() {
  const userInfo = useAuthStore((s) => s.userInfo)
  const [page, setPage] = useState(1)

  const { data, isLoading } = useQuery({
    queryKey: ['refunds', page],
    queryFn: () => listRefunds({ user_id: userInfo!.id, page, page_size: 10 }),
    enabled: !!userInfo?.id,
  })

  if (isLoading) return <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>

  const colorMap: Record<number, string> = { 0: 'blue', 1: 'orange', 2: 'red', 3: 'cyan', 4: 'green' }

  const columns = [
    { title: '退货单号', dataIndex: 'id', key: 'id' },
    { title: '订单号', dataIndex: 'order_id', key: 'order_id' },
    { title: '退款金额', dataIndex: 'amount', key: 'amount', render: (a: number) => `¥${(a / 100).toFixed(2)}` },
    { title: '原因', dataIndex: 'reason', key: 'reason' },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: number) => <Tag color={colorMap[s]}>{REFUND_STATUS_MAP[s]}</Tag> },
    { title: '申请时间', dataIndex: 'created_at', key: 'created_at', render: (t: number) => new Date(t).toLocaleDateString() },
  ]

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>我的售后</h2>
      <Table columns={columns} dataSource={data?.items || []} rowKey="id"
        pagination={{ current: page, total: data?.total || 0, onChange: setPage }} />
    </div>
  )
}
```

- [ ] **Step 5: 创建 pages/mall/UserInteractionsPage.tsx**

```tsx
import { useQuery } from '@tanstack/react-query'
import { Tabs, List, Empty, Spin } from 'antd'
import { HeartOutlined, StarOutlined } from '@ant-design/icons'
import { listToggles } from '@/api/interaction'
import { useState } from 'react'

export default function UserInteractionsPage() {
  const [action, setAction] = useState(1) // 1=点赞 2=收藏

  const { data, isLoading } = useQuery({
    queryKey: ['toggles', action],
    queryFn: () => listToggles({ action, obj_type: 1, page: 1, page_size: 50 }),
  })

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>我的互动</h2>
      <Tabs activeKey={String(action)} onChange={(k) => setAction(Number(k))}
        items={[
          { key: '1', label: <><HeartOutlined /> 点赞</> },
          { key: '2', label: <><StarOutlined /> 收藏</> },
        ]} />
      {isLoading ? (
        <div style={{ textAlign: 'center', padding: 40 }}><Spin /></div>
      ) : (
        <List dataSource={data?.items || []}
          renderItem={(item) => <List.Item>{`商品 #${item.obj_id}`} — {new Date(item.created_at).toLocaleDateString()}</List.Item>}
          locale={{ emptyText: <Empty description="暂无记录" /> }} />
      )}
    </div>
  )
}
```

- [ ] **Step 6: 更新 App.tsx — 替换剩余商城 Placeholder**

```tsx
import FlashSalePage from '@/pages/mall/FlashSalePage'
import UserCenterPage from '@/pages/mall/UserCenterPage'
import UserCouponsPage from '@/pages/mall/UserCouponsPage'
import UserAftersalesPage from '@/pages/mall/UserAftersalesPage'
import UserInteractionsPage from '@/pages/mall/UserInteractionsPage'

// Replace:
<Route path="flashsale" element={<FlashSalePage />} />
<Route path="user" element={<AuthGuard><UserCenterPage /></AuthGuard>} />
<Route path="user/coupons" element={<AuthGuard><UserCouponsPage /></AuthGuard>} />
<Route path="user/aftersales" element={<AuthGuard><UserAftersalesPage /></AuthGuard>} />
<Route path="user/interactions" element={<AuthGuard><UserInteractionsPage /></AuthGuard>} />
```

- [ ] **Step 7: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(mall): add flashsale, user center, coupons, aftersales, interactions pages"
```

---

### Task 13: 管理后台 — 商品 + 分类管理

**Files:**
- Create: `shop-frontend/src/pages/admin/goods/GoodsListPage.tsx`
- Create: `shop-frontend/src/pages/admin/goods/GoodsFormPage.tsx`
- Create: `shop-frontend/src/pages/admin/categories/CategoryListPage.tsx`
- Modify: `shop-frontend/src/App.tsx` (替换后台 Placeholder)

- [ ] **Step 1: 创建 pages/admin/goods/GoodsListPage.tsx**

```tsx
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Table, Button, Space, Input, Select, message, Popconfirm } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { listGoods, deleteGoods } from '@/api/goods'
import { useState } from 'react'

export default function GoodsListPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [categoryId, setCategoryId] = useState<number | undefined>()

  const { data, isLoading } = useQuery({
    queryKey: ['admin-goods', page, keyword, categoryId],
    queryFn: () => listGoods({ page, page_size: 10, keyword: keyword || undefined, category_id: categoryId }),
  })

  const deleteMutation = useMutation({
    mutationFn: deleteGoods,
    onSuccess: () => { message.success('已删除'); queryClient.invalidateQueries({ queryKey: ['admin-goods'] }) },
  })

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 60 },
    { title: '图片', dataIndex: 'cover_image', key: 'cover_image', width: 80,
      render: (url: string) => <img src={url || '/placeholder.png'} alt="" style={{ width: 48, height: 48, objectFit: 'cover' }} />,
    },
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '价格', dataIndex: 'price', key: 'price', render: (p: number) => `¥${(p / 100).toFixed(2)}` },
    { title: '库存', dataIndex: 'stock', key: 'stock' },
    { title: '销量', dataIndex: 'sale', key: 'sale' },
    {
      title: '操作', key: 'action',
      render: (_: unknown, record: { id: number }) => (
        <Space>
          <a onClick={() => navigate(`/admin/goods/${record.id}/edit`)}>编辑</a>
          <Popconfirm title="确定删除？" onConfirm={() => deleteMutation.mutate({ id: record.id })}>
            <a>删除</a>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <Space>
          <Input.Search placeholder="搜索商品" onSearch={(v) => setKeyword(v)} style={{ width: 200 }} allowClear />
          <Select placeholder="分类筛选" allowClear style={{ width: 150 }}
            onChange={(v) => setCategoryId(v)} options={[]} />
        </Space>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => navigate('/admin/goods/create')}>新增商品</Button>
      </div>
      <Table columns={columns} dataSource={data?.items || []} rowKey="id" loading={isLoading}
        pagination={{ current: page, total: data?.total || 0, onChange: setPage }} />
    </div>
  )
}
```

- [ ] **Step 2: 创建 pages/admin/goods/GoodsFormPage.tsx**

```tsx
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery, useMutation } from '@tanstack/react-query'
import { Form, Input, InputNumber, Button, Card, message, Spin } from 'antd'
import { createGoods, updateGoods, getGoods } from '@/api/goods'
import type { CreateGoodsReq, UpdateGoodsReq } from '@/types'

export default function GoodsFormPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [form] = Form.useForm()
  const isEdit = !!id

  const { data, isLoading: detailLoading } = useQuery({
    queryKey: ['goods', id],
    queryFn: () => getGoods({ id: Number(id) }),
    enabled: isEdit,
  })

  const mutation = useMutation({
    mutationFn: isEdit
      ? (values: UpdateGoodsReq) => updateGoods({ ...values, id: Number(id) })
      : (values: CreateGoodsReq) => createGoods(values),
    onSuccess: () => { message.success(isEdit ? '已更新' : '已创建'); navigate('/admin/goods') },
    onError: () => message.error('操作失败'),
  })

  if (isEdit && detailLoading) return <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>

  return (
    <Card title={isEdit ? '编辑商品' : '新增商品'}>
      <Form form={form} layout="vertical" initialValues={isEdit ? data?.goods : undefined}
        onFinish={(values) => mutation.mutate(values)} style={{ maxWidth: 600 }}>
        <Form.Item name="name" label="商品名称" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Form.Item name="price" label="价格(分)" rules={[{ required: true }]}>
          <InputNumber min={1} style={{ width: '100%' }} />
        </Form.Item>
        <Form.Item name="brand" label="品牌">
          <Input />
        </Form.Item>
        <Form.Item name="stock" label="库存" rules={[{ required: true }]}>
          <InputNumber min={0} style={{ width: '100%' }} />
        </Form.Item>
        <Form.Item name="category_id" label="分类ID">
          <InputNumber min={0} style={{ width: '100%' }} />
        </Form.Item>
        <Form.Item name="tags" label="标签">
          <Input placeholder="逗号分隔" />
        </Form.Item>
        <Form.Item name="cover_image" label="封面图URL">
          <Input />
        </Form.Item>
        <Form.Item name="detail_info" label="商品详情(JSON)">
          <Input.TextArea rows={6} />
        </Form.Item>
        <Form.Item>
          <Space>
            <Button type="primary" htmlType="submit" loading={mutation.isPending}>保存</Button>
            <Button onClick={() => navigate('/admin/goods')}>取消</Button>
          </Space>
        </Form.Item>
      </Form>
    </Card>
  )
}
```

- [ ] **Step 3: 创建 pages/admin/categories/CategoryListPage.tsx**

```tsx
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Table, Button, Modal, Form, Input, InputNumber, Space, message } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { getAllCategories, createCategory, updateCategory, deleteCategory } from '@/api/goods'
import { useState } from 'react'
import type { CategoryInfo } from '@/types'

export default function CategoryListPage() {
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<CategoryInfo | null>(null)
  const [form] = Form.useForm()

  const { data, isLoading } = useQuery({
    queryKey: ['allCategories'],
    queryFn: getAllCategories,
  })

  const createMutation = useMutation({
    mutationFn: createCategory,
    onSuccess: () => { message.success('已创建'); queryClient.invalidateQueries({ queryKey: ['allCategories'] }); setModalOpen(false); form.resetFields() },
  })

  const updateMutation = useMutation({
    mutationFn: updateCategory,
    onSuccess: () => { message.success('已更新'); queryClient.invalidateQueries({ queryKey: ['allCategories'] }); setModalOpen(false); setEditing(null); form.resetFields() },
  })

  const deleteMutation = useMutation({
    mutationFn: deleteCategory,
    onSuccess: () => { message.success('已删除'); queryClient.invalidateQueries({ queryKey: ['allCategories'] }) },
  })

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 60 },
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '父级ID', dataIndex: 'parent_id', key: 'parent_id' },
    { title: '层级', dataIndex: 'level', key: 'level' },
    { title: '排序', dataIndex: 'sort', key: 'sort' },
    {
      title: '操作', key: 'action',
      render: (_: unknown, record: CategoryInfo) => (
        <Space>
          <a onClick={() => { setEditing(record); form.setFieldsValue(record); setModalOpen(true) }}>编辑</a>
          <a onClick={() => deleteMutation.mutate({ id: record.id })}>删除</a>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Button type="primary" icon={<PlusOutlined />} style={{ marginBottom: 16 }}
        onClick={() => { setEditing(null); form.resetFields(); setModalOpen(true) }}>新增分类</Button>
      <Table columns={columns} dataSource={data?.items || []} rowKey="id" loading={isLoading} />
      <Modal title={editing ? '编辑分类' : '新增分类'} open={modalOpen}
        onOk={() => form.validateFields().then((vals) => {
          if (editing) { updateMutation.mutate({ ...vals, id: editing.id }) }
          else { createMutation.mutate(vals) }
        })} onCancel={() => { setModalOpen(false); setEditing(null) }}
        confirmLoading={createMutation.isPending || updateMutation.isPending}>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="parent_id" label="父级ID"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="level" label="层级"><InputNumber min={1} max={3} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="icon_url" label="图标URL"><Input /></Form.Item>
          <Form.Item name="sort" label="排序"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
```

- [ ] **Step 4: 更新 App.tsx — 替换后台商品/分类 Placeholder**

```tsx
import GoodsListPage from '@/pages/admin/goods/GoodsListPage'
import GoodsFormPage from '@/pages/admin/goods/GoodsFormPage'
import CategoryListPage from '@/pages/admin/categories/CategoryListPage'

// Replace:
<Route path="goods" element={<GoodsListPage />} />
<Route path="goods/create" element={<GoodsFormPage />} />
<Route path="goods/:id/edit" element={<GoodsFormPage />} />
<Route path="categories" element={<CategoryListPage />} />
```

- [ ] **Step 5: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(admin): add goods management and category management pages"
```

---

### Task 14: 管理后台 — 订单 + 优惠券管理

**Files:**
- Create: `shop-frontend/src/pages/admin/orders/OrderListPage.tsx`
- Create: `shop-frontend/src/pages/admin/orders/OrderDetailPage.tsx`
- Create: `shop-frontend/src/pages/admin/coupons/CouponListPage.tsx`
- Modify: `shop-frontend/src/App.tsx` (替换 Placeholder)

- [ ] **Step 1: 创建 pages/admin/orders/OrderListPage.tsx**

```tsx
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Table, Tag, Input, Select, Space, Button, message } from 'antd'
import { listOrders, shipOrder } from '@/api/order'
import { ORDER_STATUS_MAP, PAY_TYPE_MAP } from '@/utils/constants'
import { useNavigate } from 'react-router-dom'
import { useState } from 'react'

export default function AdminOrderListPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [status, setStatus] = useState<number | undefined>()
  const [keyword, setKeyword] = useState('')

  const { data, isLoading } = useQuery({
    queryKey: ['admin-orders', page, status, keyword],
    queryFn: () => listOrders({ page, page_size: 10, status: status as any, number: keyword || undefined }),
  })

  const shipMutation = useMutation({
    mutationFn: shipOrder,
    onSuccess: () => { message.success('已发货'); queryClient.invalidateQueries({ queryKey: ['admin-orders'] }) },
  })

  const statusColorMap: Record<number, string> = { 1: 'blue', 2: 'orange', 3: 'cyan', 4: 'green', 5: 'green', 6: 'default', 7: 'red' }

  const columns = [
    { title: '订单号', dataIndex: 'number', key: 'number' },
    { title: '用户ID', dataIndex: 'user_id', key: 'user_id' },
    { title: '金额', dataIndex: 'actual_price', key: 'actual_price', render: (p: number) => `¥${(p / 100).toFixed(2)}` },
    {
      title: '状态', dataIndex: 'status', key: 'status',
      render: (s: number) => <Tag color={statusColorMap[s] || 'default'}>{ORDER_STATUS_MAP[s]}</Tag>,
    },
    { title: '收货人', dataIndex: 'consignee_name', key: 'consignee_name' },
    { title: '时间', dataIndex: 'created_at', key: 'created_at', render: (t: number) => new Date(t).toLocaleDateString() },
    {
      title: '操作', key: 'action',
      render: (_: unknown, record: { id: number; status: number }) => (
        <Space>
          <a onClick={() => navigate(`/admin/orders/${record.id}`)}>详情</a>
          {record.status === 2 && (
            <a onClick={() => {
              const tracking = prompt('请输入快递单号：')
              const carrier = prompt('请输入快递公司：')
              if (tracking && carrier) shipMutation.mutate({ id: record.id, tracking_no: tracking, carrier })
            }}>发货</a>
          )}
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Input.Search placeholder="搜索订单号" onSearch={setKeyword} style={{ width: 200 }} allowClear />
        <Select placeholder="状态筛选" allowClear style={{ width: 120 }} onChange={setStatus}
          options={Object.entries(ORDER_STATUS_MAP).map(([k, v]) => ({ value: Number(k), label: v }))} />
      </Space>
      <Table columns={columns} dataSource={data?.items || []} rowKey="id" loading={isLoading}
        pagination={{ current: page, total: data?.total || 0, onChange: setPage }} />
    </div>
  )
}
```

- [ ] **Step 2: 创建 pages/admin/orders/OrderDetailPage.tsx**

```tsx
import { useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Card, Descriptions, Tag, List, Spin, Typography } from 'antd'
import { getOrder } from '@/api/order'
import { ORDER_STATUS_MAP, PAY_TYPE_MAP } from '@/utils/constants'

const { Title } = Typography

export default function AdminOrderDetailPage() {
  const { id } = useParams<{ id: string }>()

  const { data, isLoading } = useQuery({
    queryKey: ['order', Number(id)],
    queryFn: () => getOrder({ id: Number(id) }),
    enabled: !!id,
  })

  if (isLoading) return <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>
  if (!data) return <div>订单不存在</div>

  const { order, goods } = data

  return (
    <div>
      <Title level={3}>订单详情 — {order.number}</Title>
      <Card style={{ marginBottom: 24 }}>
        <Descriptions column={2} size="small">
          <Descriptions.Item label="订单状态"><Tag>{ORDER_STATUS_MAP[order.status]}</Tag></Descriptions.Item>
          <Descriptions.Item label="支付方式">{PAY_TYPE_MAP[order.pay_type] || '未支付'}</Descriptions.Item>
          <Descriptions.Item label="收货人">{order.consignee_name}</Descriptions.Item>
          <Descriptions.Item label="联系电话">{order.consignee_phone}</Descriptions.Item>
          <Descriptions.Item label="收货地址" span={2}>{order.consignee_address}</Descriptions.Item>
          <Descriptions.Item label="商品总额">¥{(order.price / 100).toFixed(2)}</Descriptions.Item>
          <Descriptions.Item label="实付金额"><span style={{ color: '#ff4d4f', fontWeight: 700 }}>¥{(order.actual_price / 100).toFixed(2)}</span></Descriptions.Item>
          <Descriptions.Item label="用户ID">{order.user_id}</Descriptions.Item>
          <Descriptions.Item label="创建时间">{new Date(order.created_at).toLocaleString()}</Descriptions.Item>
        </Descriptions>
      </Card>
      <Card title="商品清单">
        <List dataSource={goods} renderItem={(item) => (
          <List.Item>
            <div style={{ display: 'flex', gap: 12, alignItems: 'center', width: '100%' }}>
              <img src={item.goods_image || '/placeholder.png'} alt="" style={{ width: 60, height: 60, objectFit: 'cover', borderRadius: 4 }} />
              <span style={{ flex: 1 }}>{item.goods_name}</span>
              <span>¥{(item.price / 100).toFixed(2)} &times; {item.count}</span>
            </div>
          </List.Item>
        )} />
      </Card>
    </div>
  )
}
```

- [ ] **Step 3: 创建 pages/admin/coupons/CouponListPage.tsx**

```tsx
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Table, Button, Modal, Form, Input, InputNumber, Select, DatePicker, Space, message, Tag } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { listCoupons, createCoupon, updateCoupon, deleteCoupon } from '@/api/coupon'
import { COUPON_TYPE_MAP } from '@/utils/constants'
import { CouponType, type CouponInfo } from '@/types'
import { useState } from 'react'
import dayjs from 'dayjs'

export default function CouponListPage() {
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<CouponInfo | null>(null)
  const [form] = Form.useForm()
  const [page, setPage] = useState(1)

  const { data, isLoading } = useQuery({
    queryKey: ['admin-coupons', page],
    queryFn: () => listCoupons({ page, page_size: 10 }),
  })

  const createMutation = useMutation({
    mutationFn: createCoupon,
    onSuccess: () => { message.success('已创建'); queryClient.invalidateQueries({ queryKey: ['admin-coupons'] }); setModalOpen(false); form.resetFields() },
  })

  const updateMutation = useMutation({
    mutationFn: updateCoupon,
    onSuccess: () => { message.success('已更新'); queryClient.invalidateQueries({ queryKey: ['admin-coupons'] }); setModalOpen(false); setEditing(null); form.resetFields() },
  })

  const deleteMutation = useMutation({
    mutationFn: deleteCoupon,
    onSuccess: () => { message.success('已删除'); queryClient.invalidateQueries({ queryKey: ['admin-coupons'] }) },
  })

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 60 },
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '类型', dataIndex: 'type', key: 'type', render: (t: number) => <Tag>{COUPON_TYPE_MAP[t]}</Tag> },
    { title: '金额/折扣', dataIndex: 'amount', key: 'amount', render: (a: number) => `¥${(a / 100).toFixed(2)}` },
    { title: '最低消费', dataIndex: 'min_amount', key: 'min_amount', render: (a: number) => `¥${(a / 100).toFixed(2)}` },
    { title: '已领/总量', key: 'received', render: (_: unknown, r: CouponInfo) => `${r.received}/${r.total}` },
    {
      title: '操作', key: 'action',
      render: (_: unknown, record: CouponInfo) => (
        <Space>
          <a onClick={() => {
            setEditing(record)
            form.setFieldsValue({ ...record, start_time: dayjs(record.start_time), end_time: dayjs(record.end_time) })
            setModalOpen(true)
          }}>编辑</a>
          <a onClick={() => deleteMutation.mutate({ id: record.id })}>删除</a>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Button type="primary" icon={<PlusOutlined />} style={{ marginBottom: 16 }}
        onClick={() => { setEditing(null); form.resetFields(); setModalOpen(true) }}>新增优惠券</Button>
      <Table columns={columns} dataSource={data?.items || []} rowKey="id" loading={isLoading}
        pagination={{ current: page, total: data?.total || 0, onChange: setPage }} />
      <Modal title={editing ? '编辑优惠券' : '新增优惠券'} open={modalOpen} width={600}
        onOk={() => form.validateFields().then((vals) => {
          const data = { ...vals, start_time: vals.start_time.format('YYYY-MM-DD HH:mm:ss'), end_time: vals.end_time.format('YYYY-MM-DD HH:mm:ss') }
          if (editing) { updateMutation.mutate({ ...data, id: editing.id }) }
          else { createMutation.mutate(data) }
        })} onCancel={() => { setModalOpen(false); setEditing(null) }}
        confirmLoading={createMutation.isPending || updateMutation.isPending}>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="type" label="类型" rules={[{ required: true }]}>
            <Select options={Object.entries(COUPON_TYPE_MAP).map(([k, v]) => ({ value: Number(k), label: v }))} />
          </Form.Item>
          <Form.Item name="amount" label="优惠金额(分)" rules={[{ required: true }]}><InputNumber min={1} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="min_amount" label="最低消费(分)"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="total" label="发行总量" rules={[{ required: true }]}><InputNumber min={1} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="expire_days" label="有效天数" rules={[{ required: true }]}><InputNumber min={1} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="start_time" label="开始时间" rules={[{ required: true }]}><DatePicker showTime style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="end_time" label="结束时间" rules={[{ required: true }]}><DatePicker showTime style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="per_user_limit" label="每人限领"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="goods_id" label="限定商品ID(0=通用)"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
```

- [ ] **Step 4: 更新 App.tsx**

```tsx
import AdminOrderListPage from '@/pages/admin/orders/OrderListPage'
import AdminOrderDetailPage from '@/pages/admin/orders/OrderDetailPage'
import CouponListPage from '@/pages/admin/coupons/CouponListPage'

// Replace:
<Route path="orders" element={<AdminOrderListPage />} />
<Route path="orders/:id" element={<AdminOrderDetailPage />} />
<Route path="coupons" element={<CouponListPage />} />
```

- [ ] **Step 5: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(admin): add order management and coupon management pages"
```

---

### Task 15: 管理后台 — 余下页面 + 仪表盘

**Files:**
- Create: `shop-frontend/src/pages/admin/DashboardPage.tsx`
- Create: `shop-frontend/src/pages/admin/users/UserListPage.tsx`
- Create: `shop-frontend/src/pages/admin/flashsales/FlashSaleManagePage.tsx`
- Create: `shop-frontend/src/pages/admin/aftersales/AftersaleListPage.tsx`
- Create: `shop-frontend/src/pages/admin/data/DataStatsPage.tsx`
- Create: `shop-frontend/src/stores/cartStore.ts`
- Modify: `shop-frontend/src/App.tsx` (替换全部剩余 Placeholder)

- [ ] **Step 1: 创建 pages/admin/DashboardPage.tsx**

```tsx
import { Card, Row, Col, Statistic } from 'antd'
import { ShoppingCartOutlined, UserOutlined, DollarOutlined, OrderedListOutlined } from '@ant-design/icons'

export default function DashboardPage() {
  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>仪表盘</h2>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="今日订单" value={0} prefix={<OrderedListOutlined />} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="今日收入" value={0} prefix={<DollarOutlined />} precision={2} suffix="元" /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="新增用户" value={0} prefix={<UserOutlined />} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="在售商品" value={0} prefix={<ShoppingCartOutlined />} /></Card>
        </Col>
      </Row>
      <Card style={{ marginTop: 24 }}>
        <div style={{ textAlign: 'center', padding: 60, color: '#999' }}>
          图表区域 — 后续可接入 @ant-design/charts 实现销售趋势、热门商品等图表
        </div>
      </Card>
    </div>
  )
}
```

- [ ] **Step 2: 创建 pages/admin/users/UserListPage.tsx**

```tsx
import { Table } from 'antd'

export default function UserListPage() {
  // Note: 后端用户管理的 API 目前未暴露用户列表接口
  // 此处展示基本结构，待后端补充 API 后接入
  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id' },
    { title: '用户名', dataIndex: 'name', key: 'name' },
    { title: '角色', dataIndex: 'role', key: 'role' },
    { title: '性别', dataIndex: 'sex', key: 'sex', render: (s: number) => (s === 1 ? '男' : '女') },
    { title: '注册时间', dataIndex: 'created_at', key: 'created_at' },
  ]

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>用户管理</h2>
      <Table columns={columns} dataSource={[]} rowKey="id" locale={{ emptyText: '暂无数据，待后端 API 接入' }} />
    </div>
  )
}
```

- [ ] **Step 3: 创建 pages/admin/flashsales/FlashSaleManagePage.tsx**

```tsx
import { Table, Button, Modal, Form, Input, InputNumber, DatePicker, Space } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { useState } from 'react'

export default function FlashSaleManagePage() {
  const [modalOpen, setModalOpen] = useState(false)
  const [form] = Form.useForm()

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id' },
    { title: '活动名称', dataIndex: 'title', key: 'title' },
    { title: '开始时间', dataIndex: 'start_time', key: 'start_time' },
    { title: '结束时间', dataIndex: 'end_time', key: 'end_time' },
    { title: '状态', dataIndex: 'status', key: 'status' },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2>秒杀活动管理</h2>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setModalOpen(true)}>新增活动</Button>
      </div>
      <Table columns={columns} dataSource={[]} rowKey="id" locale={{ emptyText: '暂无数据，待后端 API 接入' }} />
      <Modal title="新增秒杀活动" open={modalOpen} onCancel={() => setModalOpen(false)} onOk={() => setModalOpen(false)}>
        <Form form={form} layout="vertical">
          <Form.Item name="title" label="活动名称"><Input /></Form.Item>
          <Form.Item name="goods_id" label="商品ID"><InputNumber style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="sale_price" label="秒杀价(分)"><InputNumber style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="total_stock" label="秒杀库存"><InputNumber style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="start_time" label="开始时间"><DatePicker showTime style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="end_time" label="结束时间"><DatePicker showTime style={{ width: '100%' }} /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
```

- [ ] **Step 4: 创建 pages/admin/aftersales/AftersaleListPage.tsx**

```tsx
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Table, Tag, Space, Button, message } from 'antd'
import { listRefunds, approveRefund, rejectRefund, completeRefund } from '@/api/aftersale'
import { REFUND_STATUS_MAP } from '@/utils/constants'
import { RefundStatus } from '@/types'
import { useState } from 'react'

export default function AftersaleListPage() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)

  const { data, isLoading } = useQuery({
    queryKey: ['admin-refunds', page],
    queryFn: () => listRefunds({ page, page_size: 10 }),
  })

  const approveMutation = useMutation({
    mutationFn: approveRefund,
    onSuccess: () => { message.success('已同意'); queryClient.invalidateQueries({ queryKey: ['admin-refunds'] }) },
  })

  const rejectMutation = useMutation({
    mutationFn: rejectRefund,
    onSuccess: () => { message.success('已拒绝'); queryClient.invalidateQueries({ queryKey: ['admin-refunds'] }) },
  })

  const completeMutation = useMutation({
    mutationFn: completeRefund,
    onSuccess: () => { message.success('退款完成'); queryClient.invalidateQueries({ queryKey: ['admin-refunds'] }) },
  })

  const colorMap: Record<number, string> = { 0: 'blue', 1: 'orange', 2: 'red', 3: 'cyan', 4: 'green' }

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 60 },
    { title: '订单ID', dataIndex: 'order_id', key: 'order_id' },
    { title: '用户ID', dataIndex: 'user_id', key: 'user_id' },
    { title: '退款金额', dataIndex: 'amount', key: 'amount', render: (a: number) => `¥${(a / 100).toFixed(2)}` },
    { title: '原因', dataIndex: 'reason', key: 'reason' },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: number) => <Tag color={colorMap[s]}>{REFUND_STATUS_MAP[s]}</Tag> },
    { title: '时间', dataIndex: 'created_at', key: 'created_at', render: (t: number) => new Date(t).toLocaleDateString() },
    {
      title: '操作', key: 'action',
      render: (_: unknown, record: { id: number; status: number }) => (
        <Space>
          {record.status === RefundStatus.PENDING && (
            <>
              <Button size="small" type="primary" onClick={() => approveMutation.mutate({ id: record.id })}>同意</Button>
              <Button size="small" danger onClick={() => {
                const reason = prompt('拒绝原因：')
                if (reason) rejectMutation.mutate({ id: record.id, reason })
              }}>拒绝</Button>
            </>
          )}
          {record.status === RefundStatus.RETURNED && (
            <Button size="small" type="primary" onClick={() => completeMutation.mutate({ id: record.id })}>确认退款</Button>
          )}
        </Space>
      ),
    },
  ]

  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>售后审批</h2>
      <Table columns={columns} dataSource={data?.items || []} rowKey="id" loading={isLoading}
        pagination={{ current: page, total: data?.total || 0, onChange: setPage }} />
    </div>
  )
}
```

- [ ] **Step 5: 创建 pages/admin/data/DataStatsPage.tsx**

```tsx
import { Card, Row, Col, Statistic } from 'antd'
import { ShoppingCartOutlined, DollarOutlined, UserOutlined, RiseOutlined } from '@ant-design/icons'

export default function DataStatsPage() {
  return (
    <div>
      <h2 style={{ marginBottom: 24 }}>数据统计</h2>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="总订单数" value={0} prefix={<ShoppingCartOutlined />} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="总销售额" value={0} prefix={<DollarOutlined />} precision={2} suffix="元" /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="总用户数" value={0} prefix={<UserOutlined />} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="转化率" value={0} prefix={<RiseOutlined />} suffix="%" /></Card>
        </Col>
      </Row>
      <Card style={{ marginTop: 24 }}>
        <div style={{ textAlign: 'center', padding: 60, color: '#999' }}>
          详细统计图表 — 后续可接入 @ant-design/charts 实现趋势图、饼图等
        </div>
      </Card>
    </div>
  )
}
```

- [ ] **Step 6: 创建 stores/cartStore.ts — 未登录购物车**

```typescript
import { create } from 'zustand'

interface LocalCartItem {
  goods_id: number
  goods_name: string
  goods_image: string
  price: number
  count: number
}

interface CartState {
  items: LocalCartItem[]
  addItem: (item: LocalCartItem) => void
  removeItem: (goodsId: number) => void
  clear: () => void
  getItems: () => LocalCartItem[]
}

const CART_KEY = 'local_cart'

const loadFromStorage = (): LocalCartItem[] => {
  try {
    const raw = localStorage.getItem(CART_KEY)
    return raw ? JSON.parse(raw) : []
  } catch { return [] }
}

const saveToStorage = (items: LocalCartItem[]) => {
  localStorage.setItem(CART_KEY, JSON.stringify(items))
}

export const useCartStore = create<CartState>((set, get) => ({
  items: loadFromStorage(),

  addItem: (item) => {
    const items = [...get().items]
    const idx = items.findIndex((i) => i.goods_id === item.goods_id)
    if (idx >= 0) {
      items[idx].count += item.count
    } else {
      items.push(item)
    }
    saveToStorage(items)
    set({ items })
  },

  removeItem: (goodsId) => {
    const items = get().items.filter((i) => i.goods_id !== goodsId)
    saveToStorage(items)
    set({ items })
  },

  clear: () => {
    localStorage.removeItem(CART_KEY)
    set({ items: [] })
  },

  getItems: () => get().items,
}))
```

- [ ] **Step 7: 更新 App.tsx — 替换全部剩余后台 Placeholder**

```tsx
import DashboardPage from '@/pages/admin/DashboardPage'
import UserListPage from '@/pages/admin/users/UserListPage'
import FlashSaleManagePage from '@/pages/admin/flashsales/FlashSaleManagePage'
import AftersaleListPage from '@/pages/admin/aftersales/AftersaleListPage'
import DataStatsPage from '@/pages/admin/data/DataStatsPage'

// Replace:
<Route index element={<DashboardPage />} />
<Route path="users" element={<UserListPage />} />
<Route path="flashsales" element={<FlashSaleManagePage />} />
<Route path="aftersales" element={<AftersaleListPage />} />
<Route path="data" element={<DataStatsPage />} />
```

此时 App.tsx 中 `Placeholder` 组件引用可移除。

- [ ] **Step 8: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(admin): add dashboard, users, flashsale, aftersale, data stats pages"
```

---

### Task 16: Vite 路径别名 + 构建验证

**Files:**
- Modify: `shop-frontend/vite.config.ts` (添加路径别名)
- Create: `shop-frontend/public/placeholder.png`

**Interfaces:**
- Consumes: 全部完成代码
- Produces: `pnpm build` 可成功构建

- [ ] **Step 1: 更新 vite.config.ts — 添加 @ 别名**

```typescript
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src'),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/v1': {
        target: 'http://localhost:8000',
        changeOrigin: true,
      },
    },
  },
})
```

- [ ] **Step 2: 创建 public/placeholder.png — 占位商品图片**

```bash
cd shop-frontend/public
# 创建 1x1 透明 PNG 作为占位图
echo -n "" > placeholder.png
```

- [ ] **Step 3: 验证构建**

```bash
cd shop-frontend && pnpm tsc -b && pnpm build
```
Expected: 输出 `dist/` 目录，无 TypeScript 错误，构建成功

- [ ] **Step 4: 验证 dev server**

```bash
cd shop-frontend && pnpm dev
```
Expected: 页面正常渲染，路由跳转正常

- [ ] **Step 5: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(build): add path alias, placeholder image, verify build"
```

---

### Task 17: 测试基础配置 + 示例测试

**Files:**
- Create: `shop-frontend/src/test/setup.ts`
- Create: `shop-frontend/src/components/__tests__/AuthGuard.test.tsx`
- Modify: `shop-frontend/vite.config.ts` (添加 test 配置)
- Modify: `shop-frontend/package.json` (添加测试依赖)

- [ ] **Step 1: 安装测试依赖**

```bash
cd shop-frontend && pnpm add -D @testing-library/react @testing-library/jest-dom @testing-library/user-event jsdom msw
```

- [ ] **Step 2: 更新 vite.config.ts — 添加 vitest 配置**

在 `defineConfig` 中添加:
```typescript
test: {
  globals: true,
  environment: 'jsdom',
  setupFiles: './src/test/setup.ts',
  css: true,
},
```

- [ ] **Step 3: 创建 src/test/setup.ts**

```typescript
import '@testing-library/jest-dom'
```

- [ ] **Step 4: 创建 src/components/__tests__/AuthGuard.test.tsx**

```tsx
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import AuthGuard from '../AuthGuard'

// Mock useAuthStore
vi.mock('@/stores/authStore', () => ({
  useAuthStore: vi.fn(),
}))

import { useAuthStore } from '@/stores/authStore'

const mockUseAuthStore = useAuthStore as unknown as ReturnType<typeof vi.fn>

describe('AuthGuard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders children when logged in', () => {
    mockUseAuthStore.mockImplementation((selector: (s: unknown) => unknown) => {
      const state = { isLoggedIn: true }
      return selector(state)
    })
    render(
      <MemoryRouter>
        <AuthGuard><div data-testid="protected">Protected Content</div></AuthGuard>
      </MemoryRouter>
    )
    expect(screen.getByTestId('protected')).toBeInTheDocument()
  })

  it('redirects when not logged in', () => {
    mockUseAuthStore.mockImplementation((selector: (s: unknown) => unknown) => {
      const state = { isLoggedIn: false }
      return selector(state)
    })
    render(
      <MemoryRouter initialEntries={['/cart']}>
        <AuthGuard><div data-testid="protected">Protected Content</div></AuthGuard>
      </MemoryRouter>
    )
    expect(screen.queryByTestId('protected')).not.toBeInTheDocument()
  })
})
```

- [ ] **Step 5: 运行测试**

```bash
cd shop-frontend && pnpm test
```
Expected: 测试通过

- [ ] **Step 6: Commit**

```bash
cd shop-frontend && git add -A && git commit -m "feat(test): add vitest setup, AuthGuard test"
```

---

## 自检清单

1. **Spec coverage**: 所有 spec 中的路由、页面、API 模块、认证流程、购物车、错误处理均已覆盖。图表和 E2E 标记为后续接入项。
2. **Placeholder scan**: `UserListPage` 和 `FlashSaleManagePage` 后端暂无对应 list API，标记为待后端补充。`placeholder.png` 用空文件占位，可在后续替换为真实图片。
3. **Type consistency**: Stores 接口名称与 API 模块一致，types 名称对齐后端 proto，无冲突。

---

### Plan Completion

所有 17 个 Task 覆盖了从脚手架到完整商城 + 管理后台的全流程。
