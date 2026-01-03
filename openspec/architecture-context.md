# 架构与开发信息 (Architecture & Context)

## 1. 技术栈
- **前端**: Vue 3 (Composition API), Vite, Pinia, TypeScript, Vue I18n, PWA.
- **后端**: Go 1.25+, Gin 框架, PostgreSQL 数据库.
- **基础设施**: Docker (配置已更新为支持 Postgres).

## 2. 核心设计决策
- **多语言系统**: 采用 `vue-i18n`。所有静态文本应从语言包 (`src/locales/`) 中获取，禁止在组件模板中硬编码 UI 文本。
- **类型安全**: 严格使用 TypeScript 定义模型和接口。管理员功能模块应使用 `LocalizedText` 接口处理多语言字段。
- **通信层**: 统一使用 `src/services/api.ts`。客户端 Token (User/Admin) 自动注入。
- **路由规范**: 团购功能统一前缀为 `/group`，不再使用 `/group-buy`。

## 3. 开发规范 (iFlow 补发)
- **前后端一致性**: 后端返回的 JSON 字段名与前端 Store 定义必须严格对应 (如 `productId` vs `id`)。
- **系统性修复**: 禁止“打地鼠”修复。任何修改前必须运行 `npm run type-check` 并分析全局影响。

## 4. 运行配置 (本地测试) - 已验证
- **前端**: `http://localhost:5173` (通过 `npm run dev`)
- **后端**: `http://localhost:8080` (通过 `go run cmd/main.go`)
- **数据库**: 
    - **类型**: PostgreSQL
    - **Host**: `localhost:5432`
    - **User**: `postgres`
    - **Password**: `Clb119520919!`
    - **DB Name**: `sushi`
