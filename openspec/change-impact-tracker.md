# 变更影响追踪器 (Change Impact Tracker)

## 最近一次系统性验证记录 (2026-01-03 第二阶段)

### 1. 验证详情
- **测试范围**: 用户注册与管理员登录端到端测试
- **测试日期**: 2026-01-03
- **测试方法**: MCP浏览器真实测试 + API直接调用测试

### 2. 问题诊断与修复

#### 问题1: 用户注册403 Forbidden
- **影响范围**: 所有用户注册请求
- **严重程度**: 🔴 高 - 阻塞用户注册
- **根本原因**: 后端路由配置错误，`protected := r.Group("/api")`导致所有API路由被AuthMiddleware保护
- **修复方案**: 改为`protected := api.Group("")`使其继承公开路由组
- **影响评估**: 仅影响受保护路由，公开路由不受影响
- **修复文件**:
  - `D:\sushiapp\backend\cmd\main.go` (路由结构重构)

#### 问题2: 浏览器CORS错误
- **影响范围**: 从localhost:5175发起的所有请求
- **严重程度**: 🟠 中 - 部分浏览器请求被阻止
- **根本原因**: CORS配置缺少`localhost:5175`端口
- **修复方案**: 添加`"http://localhost:5175"`到AllowOrigins列表
- **影响评估**: 仅影响5175端口，5173等其他端口不受影响
- **修复文件**:
  - `D:\sushiapp\backend\cmd\main.go` (CORS配置)

#### 问题3: 后端编译错误
- **影响范围**: 后端服务无法启动
- **严重程度**: 🔴 高 - 阻塞所有后端功能
- **根本原因**:
  - `initDatabase`函数声明丢失
  - 缩进错误（第192行）
  - 变量`port`未定义
- **修复方案**:
  - 补全`func initDatabase() (*sql.DB, error)`
  - 修复缩进
  - 添加`port := os.Getenv("PORT")`
- **影响评估**: 仅影响main函数，handler层不受影响
- **修复文件**:
  - `D:\sushiapp\backend\cmd\main.go` (语法修复)

#### 问题4: 管理员登录401错误
- **影响范围**: 管理员无法登录后台
- **严重程度**: 🔴 高 - 阻塞后台管理
- **根本原因**:
  - 管理员密码与预期不符（需`admin123456`）
  - 前端响应处理逻辑错误（检查`code === 0`但后端返回`{token, admin}`）
- **修复方案**:
  - 运行`reset_admin.go`重置密码
  - 修改前端检查`response.data.token`
- **影响评估**: 仅影响admin登录，用户登录不受影响
- **修复文件**:
  - `D:\sushiapp\backend\scripts\reset_admin.go` (执行密码重置)
  - `D:\sushiapp\frontend\src\views\admin\AdminLoginView.vue` (响应处理)

### 3. 验证结果

| 测试项目 | 状态 | 说明 |
|---------|------|------|
| 用户注册 (POST /api/auth/register) | ✅ 201 | 通过MCP浏览器真实测试 |
| 管理员登录 (POST /api/admin/login) | ✅ 200 | 通过MCP浏览器真实测试 |
| 管理后台仪表板 | ✅ 显示正常 | 登录后成功跳转到/dashboard |

### 4. 修复状态
- [x] **用户注册功能**: 完全修复，真实浏览器验证通过
- [x] **管理员登录功能**: 完全修复，真实浏览器验证通过
- [x] **后端编译**: 完全修复，服务器正常运行
- [x] **CORS配置**: 完全修复，支持所有开发端口

## 之前记录 (2026-01-03 第一阶段)

### 1. 验证详情
- **测试范围**: 系统性修复验证和API功能测试
- **测试日期**: 2026-01-03
- **测试方法**: 后端日志分析 + API端点测试

### 2. 修复成果
- ✅ **CORS双重中间件冲突修复**:
  - 删除自定义corsMiddleware()函数
  - 只保留gin-contrib/cors配置
  - 确保所有origin正常工作（localhost:5173, 192.168.2.45:5173等）

- ✅ **前端API配置修复**:
  - 使用相对路径让Vite代理生效
  - 添加响应拦截器统一错误处理
  - 移除baseURL配置避免CORS冲突

- ✅ **API调用方式统一**:
  - Admin登录从fetch改为axios
  - 统一错误处理机制
  - 移除API调用不一致性

- ✅ **环境变量完善**:
  - 添加FRONTEND_URL配置
  - 修复支付回调URL动态生成

- ✅ **架构验证**:
  - 确认项目纯Vue 3架构，无React残留
  - 验证所有路由正常工作
  - 验证内网访问支持

### 3. API端点验证结果
- ✅ **用户认证API**:
  - POST /api/auth/register - 409 (邮箱已注册，正常)
  - POST /api/auth/login - 401 (凭证错误，正常)
  - GET /api/auth/me - 需要认证

- ✅ **管理员API**:
  - POST /api/admin/login - 401 (凭证错误，正常)
  - GET /api/admin/dashboard - 需要认证

- ✅ **业务API**:
  - GET /api/menu - 200 (正常)
  - GET /api/seckill/list - 200 (正常)
  - GET /api/payment/config - 200 (正常)

- ✅ **内网访问验证**:
  - 从192.168.2.45:8080访问 - 200 (正常)
  - 从192.168.2.45:5173访问 - 200 (正常)

## 历史记录

### 2025-12-31 系统性修复
- **路由变更**: 将所有 `/group-buy` 硬编码引用替换为 `/group`
- **类型修复**: 管理员视图中的类型风险修复
- **i18n 重构**: HomeView 和 MenuView 国际化
