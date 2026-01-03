# Project Context

## Purpose
亚琛寿司团购 PWA - 为德国亚琛地区学生提供日式寿司团购服务的渐进式 Web 应用。

## Tech Stack
- **Frontend**: Vue 3 + TypeScript + Vite + Pinia + vue-i18n + vite-plugin-pWA
- **Backend**: Go + Gin 框架
- **Database**: PostgreSQL + lib/pq driver
- **Payment**: Stripe
- **Authentication**: JWT

## Project Conventions

### Code Style
- Go: 使用 `gofmt` 格式化，遵循 Go 官方编码规范
- TypeScript/Vue: ESLint + Prettier，Vue 3 Composition API

### Architecture Patterns
- RESTful API 设计
- 分层架构：Handler -> Service -> Repository
- Pinia 状态管理 + Vue Router 路由守卫

### Testing Strategy
- 前端：vite build 类型检查
- 后端：单元测试验证业务逻辑

### Git Workflow
- 功能分支工作流
- 提交信息：feat/fix/docs: 简短描述

## Domain Context
- **目标用户**: 德国亚琛工业大学学生
- **多语言支持**: 德语、英语、中文
- **业务场景**: 团购、秒杀活动
- **支付方式**: 欧洲主流信用卡（Stripe）

## Important Constraints
- GDPR 合规（欧盟通用数据保护条例）
- Stripe PCI-DSS 合规支付
- 支持渐进式 Web 应用（PWA）离线功能

## External Dependencies
- Stripe API (支付处理)
- Unsplash (商品图片)
