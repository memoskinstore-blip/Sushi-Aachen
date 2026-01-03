## Context
亚琛寿司团购PWA面向德国亚琛国际学生，需要支持德语、英语、中文三语切换。项目采用前后端分离架构，前端为PWA应用，后端为Go语言API服务。

## Goals / Non-Goals
### Goals
- 建立可安装的PWA应用，支持添加到主屏幕
- 实现三语切换框架，UI文字实时更新
- 搭建前后端联调通道，验证API通信
- 确保代码结构清晰，便于后续扩展

### Non-Goals
- 不实现用户认证系统 (后续Sprint)
- 不实现秒杀/拼团核心逻辑 (后续Sprint)
- 不实现支付功能 (后续Sprint)

## Decisions
### 1. 前端技术栈
- **框架**: Vue 3 + Composition API
- **构建工具**: Vite
- **路由**: Vue Router 4
- **状态管理**: Pinia
- **国际化**: vue-i18n v9
- **PWA插件**: vite-plugin-pwa
- **HTTP客户端**: Axios

### 2. 后端技术栈
- **语言**: Go 1.21+
- **Web框架**: Gin 或 Echo
- **ORM**: GORM
- **缓存**: Redis (预留，后续秒杀使用)

### 3. 项目目录结构
```
frontend/
├── src/
│   ├── assets/          # 静态资源
│   ├── components/      # 公共组件
│   ├── layouts/         # 布局组件
│   ├── locales/         # 语言文件
│   ├── router/          # 路由配置
│   ├── stores/          # Pinia stores
│   ├── views/           # 页面组件
│   ├── App.vue
│   └── main.ts
├── public/
│   └── icons/           # PWA图标
├── index.html
└── vite.config.ts

backend/
├── cmd/
│   └── main.go
├── internal/
│   ├── config/
│   ├── handler/
│   ├── model/
│   └── repository/
├── go.mod
└── go.sum
```

### 4. PWA配置 (manifest.json)
```json
{
  "name": "Sushi Aachen",
  "short_name": "Sushi",
  "description": "亚琛寿司团购 - 秒杀拼团",
  "lang": "de",
  "start_url": "/",
  "display": "standalone",
  "background_color": "#ffffff",
  "theme_color": "#ff6b35",
  "icons": [
    { "src": "/icons/icon-192.png", "sizes": "192x192", "type": "image/png" },
    { "src": "/icons/icon-512.png", "sizes": "512x512", "type": "image/png" }
  ]
}
```

### 5. /api/menu 接口设计
**请求**:
- Method: GET
- Path: /api/menu
- Headers: Accept-Language (可选)

**响应**:
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": 1,
      "name": { "zh": "三文鱼刺身", "de": "Lachs Sashimi", "en": "Salmon Sashimi" },
      "description": { "zh": "新鲜三文鱼", "de": "Frischer Lachs", "en": "Fresh salmon" },
      "original_price": 12.99,
      "seckill_price": 9.99,
      "stock_status": "available",
      "image_url": "/images/sushi-1.jpg"
    }
  ]
}
```

### 6. 多语言文件结构
```json
// de.json
{
  "app": {
    "name": "Sushi Aachen",
    "tagline": "Japanisches Essen bestellen"
  },
  "nav": {
    "home": "Startseite",
    "menu": "Speisekarte",
    "orders": "Bestellungen",
    "profile": "Profil"
  },
  "actions": {
    "seckill": "Schnellverkauf",
    "groupBuy": "Gruppenkauf",
    "addToHome": "Zum Startbildschirm hinzufügen"
  }
}
```

## Risks / Trade-offs
- **风险**: vite-plugin-pwa 配置复杂，可能需要调整 Workbox 设置 →  Mitigation: 使用默认配置，后续根据实际需求优化
- **风险**: 前后端跨域问题 →  Mitigation: 开发环境配置 CORS，生产环境使用 Nginx 反向代理

## Migration Plan
- 本Sprint仅创建基础框架，不涉及数据迁移
- 后续Sprint添加用户数据模型时，需遵循 GDPR 规范 (user_deleted 标志位)

## Open Questions
- [ ] 图标资源是否已有品牌设计，还是需要使用占位符？
- [ ] 后端服务部署地址 (本地还是云服务器)？
- [ ] 是否需要配置 HTTPS 开发环境 (PWA 必须)？
