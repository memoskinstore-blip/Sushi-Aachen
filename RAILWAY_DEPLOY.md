# ============================================
# Sushi Aachen - Railway 部署指南
# ============================================

## 🚀 快速开始

### 1. 准备GitHub仓库
```bash
# 确保代码已推送到GitHub
git add .
git commit -m "Prepare for Railway deployment"
git push origin main
```

### 2. 创建Railway项目

**方式一：从Railway官网创建**
1. 访问 https://railway.app
2. 使用GitHub账号登录
3. 点击 "New Project"
4. 选择 "Deploy from GitHub repo"
5. 选择你的 sushiapp 仓库

**方式二：使用Railway CLI**
```bash
# 安装Railway CLI
npm i -g @railway/cli

# 登录
railway login

# 创建项目
railway init

# 链接到GitHub仓库
railway connect
```

### 3. 添加数据库服务

在Railway项目面板中：

1. **添加 PostgreSQL**
   - 点击 "New Service" → "Database" → "PostgreSQL"
   - Railway会自动创建并设置 `DATABASE_URL`

2. **添加 Redis** (可选，用于缓存)
   - 点击 "New Service" → "Database" → "Redis"
   - Railway会自动创建并设置 `REDIS_URL`

### 4. 配置环境变量

在Railway项目设置中添加以下变量：

```env
# 必须配置
JWT_SECRET=your-32-char-min-secret-key-here

# 前端API地址（部署后更新）
VITE_API_URL=https://your-backend.railway.app

# 跨域配置
FRONTEND_URL=https://your-frontend.railway.app

# 可选：Stripe支付
# STRIPE_KEY=sk_test_xxx
```

### 5. 部署服务

**部署后端：**
1. 在Railway面板中点击 "New Service"
2. 选择 "GitHub Repo"
3. 选择后端代码所在的路径（或整个仓库，通过Dockerfile部署）
4. 设置服务名称：`backend`
5. 点击 "Deploy"

**部署前端：**
1. 同样方式添加前端服务
2. 服务名称：`frontend`
3. Railway会自动构建Nginx服务

### 6. 配置自定义域名（可选）

1. 在服务设置中点击 "Domains"
2. 添加你的域名（如 `sushi-aachen.de`）
3. 在域名提供商处添加CNAME记录指向Railway生成的URL

---

## 📋 服务架构（Railway部署）

```
┌─────────────────────────────────────────────────────┐
│                    Railway                           │
│  ┌─────────────────┐    ┌─────────────────┐         │
│  │   PostgreSQL    │    │     Redis       │         │
│  │   (Database)    │    │   (Cache)       │         │
│  └────────┬────────┘    └────────┬────────┘         │
│           │                      │                   │
│  ┌────────┴──────────────────────┴────────┐         │
│  │           Backend Service               │         │
│  │     (Go/Gin - Port 8080)               │         │
│  └─────────────────┬──────────────────────┘         │
│                    │                               │
│  ┌─────────────────┴──────────────────────┐         │
│  │           Frontend Service              │         │
│  │  (Vue + Nginx - Port 3000/80)          │         │
│  └────────────────────────────────────────┘         │
└─────────────────────────────────────────────────────┘
```

---

## ⚙️ 配置文件说明

| 文件 | 作用 |
|------|------|
| `backend/Dockerfile` | 后端Go服务构建配置 |
| `frontend/Dockerfile` | 前端Nginx服务构建配置 |
| `railway.json` | Railway部署配置 |
| `.env.railway.example` | 环境变量模板 |

---

## 🔧 常见问题

### Q: Railway如何连接数据库？
A: Railway会自动注入 `DATABASE_URL` 环境变量，后端代码使用它连接数据库。

### Q: 如何查看日志？
A: 在Railway面板中点击对应服务 → "Logs" 标签

### Q: 如何重启服务？
A: 在Railway面板中点击对应服务 → "Redeploy"

### Q: 前端如何调用后端API？
A: 前端使用 `VITE_API_URL` 环境变量，通过Nginx反向代理或直接调用

### Q: 数据库需要初始化吗？
A: 后端启动时会自动创建表结构（如需初始化数据，请手动执行）

---

## 💰 Railway定价

- **免费额度**：$5/月，500小时计算时间
- **超出部分**：按使用付费
- **建议**：对于小规模项目，免费额度通常足够

---

## 📞 获取帮助

- Railway文档：https://docs.railway.app
- Railway Discord：https://discord.gg/railway
