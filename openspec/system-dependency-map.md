# 系统依赖关系图 (System Dependency Map)

## 1. 架构概览
- **Frontend (Vue 3)**:
    - `services/api.ts`: 核心通信模块，所有外部请求的统一出口。依靠 `localStorage` 进行 Token 注入。
    - `stores/`:
        - `user.ts`: 身份验证与权限。
        - `cart.ts`: 购买流程状态。
    - `views/`:
        - `HomeView`: 促销展示。
        - `MenuView`: 商品选择。
        - `Admin/`: 后台管控。

- **Backend (Go/Gin)**:
    - `cmd/main.go`: 入口点，负责路由配置和中间件注册。
    - `internal/handler/`: 路由处理逻辑。
    - `internal/repository/`: 数据库交互。

## 2. 关键依赖关系

### 用户认证流程
```
RegisterView/LoginView -> api.ts -> POST /api/auth/register|login -> AuthHandler -> UserRepository -> PostgreSQL
```

### 管理员认证流程
```
AdminLoginView -> api.ts -> POST /api/admin/login -> AdminHandler -> AdminRepository -> PostgreSQL
```

### 数据流向
- **用户注册**: 前端表单 -> Vite代理 -> 后端AuthHandler -> 数据库
- **管理员登录**: 前端表单 -> Vite代理 -> 后端AdminHandler -> 数据库 -> JWT生成

## 3. 环境变量与配置

### 前端配置
| 变量 | 用途 | 当前状态 |
|------|------|----------|
| `VITE_API_BASE_URL` | API基础URL | 已移除，使用相对路径 |
| `VITE_APP_NAME` | 应用名称 | ✅ 正常 |

### 后端配置
| 变量 | 用途 | 当前状态 |
|------|------|----------|
| `DB_HOST/PORT/USER/PASSWORD/DB` | PostgreSQL连接 | ✅ 正常 |
| `JWT_SECRET` | Token签名密钥 | ✅ 正常 |
| `PORT` | 服务端口8080 | ✅ 正常 |
| `FRONTEND_URL` | 支付回调URL | ✅ 正常 |

## 4. CORS配置依赖

### 允许的来源
- `http://localhost:5173` - 默认Vite端口
- `http://localhost:5175` - 备用Vite端口
- `http://localhost:3000` - 备用端口
- `http://127.0.0.1:5173` - 本地IP
- `http://192.168.2.45:5173` - 内网开发
- `https://sushi-aachen.de` - 生产环境

### 中间件顺序
1. `gin.Recovery()` - 崩溃恢复
2. `requestLogger()` - 请求日志
3. `securityHeaders()` - 安全头
4. `cors.New(config)` - 跨域处理
5. `handler.AuthMiddleware()` - JWT认证（仅受保护路由）

## 5. 测试工具依赖

### MCP浏览器测试
- **用途**: 真实浏览器端到端测试
- **使用方式**: 通过MCP工具进行页面导航、表单填写、网络请求监控
- **测试覆盖**: 用户注册、管理员登录、页面渲染

### Python测试脚本
- **用途**: 直接API调用测试
- **使用方式**: `python -c "import requests..."`
- **测试覆盖**: 绕过前端直接验证后端API
