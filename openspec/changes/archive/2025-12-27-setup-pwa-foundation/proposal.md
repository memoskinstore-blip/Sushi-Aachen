# Change: Sprint 1 - PWA基础骨架与核心框架

## Why
亚琛寿司团购PWA项目需要建立一个具备多语言支持、可安装、具备基本导航的前端框架，并与后端基础服务连通。本Sprint将为后续的秒杀、拼团功能奠定技术基础。

## What Changes
- **新建前端项目 (frontend/)**: 使用 Vue 3 + Vite 技术栈，集成 PWA 插件
- **新建后端项目 (backend/)**: 使用 Go 语言，搭建基础 API 服务
- **PWA 配置**: 实现 manifest.json、Service Worker，支持"添加到主屏幕"
- **多语言框架**: 集成 vue-i18n，支持德语、英语、中文三语切换
- **基础布局**: 创建 BaseLayout 组件，包含顶部导航栏和底部标签栏
- **API 集成**: 实现 /api/menu 接口的前后端联调

## Impact
- Affected Specs:
  - `pwa-framework`: PWA 框架基础配置
  - `i18n`: 多语言支持框架
  - `api-menu`: 菜单 API 接口规范
- Affected Code:
  - `frontend/`: Vue 3 前端项目
  - `backend/`: Go 后端项目

## Timeline
- Sprint 1: 完成 PWA 骨架和核心框架
- 后续 Sprint: 秒杀功能、拼团功能、用户系统
