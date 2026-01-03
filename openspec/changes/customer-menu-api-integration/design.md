# 顾客端菜单API集成设计文档

## 1. 概述

本文档描述将顾客端菜单页面（MenuView.vue）和商品详情页面（ProductDetail.vue）从静态Mock数据迁移到从后端API动态获取数据的技术设计方案。

### 1.1 目标
- MenuView.vue 从 `GET /api/menu` 获取菜单列表
- ProductDetail.vue 从 `GET /api/product/:id` 获取商品详情
- 使用固定分类映射实现分类显示
- 完整的加载/空数据/错误状态处理

### 1.2 当前状态
| 组件 | 当前数据源 | 问题 |
|------|-----------|------|
| MenuView.vue | 硬编码静态数组 | 无法显示数据库真实数据 |
| ProductDetail.vue | 硬编码静态对象 | 无法显示数据库真实数据 |

---

## 2. 架构设计

### 2.1 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                      Frontend (Vue 3)                        │
├─────────────────────────────────────────────────────────────┤
│  MenuView.vue          ProductDetail.vue                    │
│       ↓                        ↓                             │
│  API Service            API Service                         │
│  (menuApi.ts)           (productApi.ts)                     │
│       ↓                        ↓                             │
│  axios instance         axios instance                       │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                     Backend (Go/Gin)                         │
├─────────────────────────────────────────────────────────────┤
│  GET /api/menu            GET /api/product/:id              │
│       ↓                        ↓                             │
│  MenuHandler              MenuHandler                       │
│       ↓                        ↓                             │
│  ProductRepository        ProductRepository                 │
│       ↓                        ↓                             │
│  PostgreSQL               products table                    │
└─────────────────────────────────────────────────────────────┘
```

### 2.2 数据流

```
用户访问菜单页 → MenuView.vue 组件挂载
    ↓
调用 onMounted 钩子
    ↓
触发 API 请求 (GET /api/menu)
    ↓
显示加载状态 (骨架屏)
    ↓
API 响应成功 → 解析数据 → 应用分类映射 → 更新响应式变量
    ↓
渲染菜品列表
    ↓
用户点击菜品 → 路由跳转 /product/:id
    ↓
ProductDetail.vue 挂载
    ↓
调用 onMounted 钩子 (从路由参数获取ID)
    ↓
触发 API 请求 (GET /api/product/:id)
    ↓
显示加载状态
    ↓
API 响应成功 → 解析数据 → 更新响应式变量
    ↓
渲染商品详情
```

---

## 3. 组件设计

### 3.1 MenuView.vue 修改

#### 3.1.1 新增 TypeScript 接口

```typescript
// API 响应类型
interface MenuResponse {
  code: number
  message: string
  data: MenuItem[]
}

interface MenuItem {
  id: number
  name: map[string]string      // { "de": "...", "en": "...", "zh": "..." }
  description: map[string]string
  original_price: number
  seckill_price?: number
  stock_status: string         // "available", "sold_out"
  image_url: string
}

// 分类配置
interface Category {
  id: string
  name: string                 // 分类显示名称
  icon: string
  keywords: string[]           // 匹配关键词
}

// 分类后的菜单项
interface CategorizedItem extends MenuItem {
  displayName: string
  displayDescription: string
  displayPrice: number
  categoryId: string
}
```

#### 3.1.2 组件状态

```typescript
const state = reactive({
  menuItems: [] as MenuItem[],
  categorizedItems: [] as CategorizedItem[],
  categories: [] as Category[],
  activeCategory: 'all',
  loading: true,
  error: null as string | null
})
```

#### 3.1.3 分类映射配置

```typescript
const CATEGORIES: Category[] = [
  { id: 'all', name: '全部', icon: '🍣', keywords: [] },
  { id: 'nigiri', name: 'Nigiri', icon: '🍙', keywords: ['nigiri'] },
  { id: 'maki', name: 'Maki', icon: '🍱', keywords: ['maki', 'roll'] },
  { id: 'sashimi', name: 'Sashimi', icon: '🔪', keywords: ['sashimi'] },
  { id: 'uramaki', name: 'Uramaki', icon: '🍣', keywords: ['uramaki'] },
  { id: 'tempura', name: 'Tempura', icon: '🍤', keywords: ['tempura'] },
  { id: 'soup', name: 'Soup', icon: '🍜', keywords: ['suppe', 'soup', 'miso'] },
  { id: 'salat', name: 'Salat', icon: '🥗', keywords: ['salat', 'salad'] },
  { id: 'vorspeisen', name: 'Vorspeisen', icon: '🥟', keywords: ['vorspeisen', 'gyoza', 'edamame'] },
  { id: 'special', name: 'Special', icon: '⭐', keywords: ['special', 'crazy', 'volcano', 'dragon', 'rainbow', 'torpedo'] },
  { id: 'chirashi', name: 'Chirashi', icon: '🍚', keywords: ['chirashi', 'bowl'] },
  { id: 'tartar', name: 'Tartar', icon: '🥩', keywords: ['tartar', 'carpaccio'] },
  { id: 'gunkan', name: 'Gunkan', icon: '🍙', keywords: ['gunkan'] },
  { id: 'reispapier', name: 'Reispapier', icon: '🌯', keywords: ['reispapier', 'spring'] },
  { id: 'beverages', name: 'Drinks', icon: '🫖', keywords: ['drink', 'tee', 'wasser'] }
]
```

#### 3.1.4 API 调用函数

```typescript
async function fetchMenu() {
  state.loading = true
  state.error = null
  
  try {
    const response = await api.get<MenuResponse>('/api/menu')
    
    if (response.data.code === 0) {
      state.menuItems = response.data.data
      categorizeItems()
    } else {
      state.error = '获取菜单失败'
    }
  } catch (error) {
    state.error = '网络错误，请重试'
    console.error('Failed to fetch menu:', error)
  } finally {
    state.loading = false
  }
}
```

#### 3.1.5 分类映射函数

```typescript
function categorizeItems() {
  const locale = currentLocale.value // 'de' | 'en' | 'zh'
  
  state.categorizedItems = state.menuItems.map(item => {
    const name = item.name[locale] || item.name['de'] || Object.values(item.name)[0]
    const desc = item.description?.[locale] || item.description?.['de'] || ''
    const price = item.seckill_price || item.original_price
    const categoryId = determineCategory(name)
    
    return {
      ...item,
      displayName: name,
      displayDescription: desc,
      displayPrice: price,
      categoryId
    }
  })
}

function determineCategory(itemName: string): string {
  const lowerName = itemName.toLowerCase()
  
  for (const category of CATEGORIES) {
    if (category.id === 'all') continue
    
    for (const keyword of category.keywords) {
      if (lowerName.includes(keyword.toLowerCase())) {
        return category.id
      }
    }
  }
  
  return 'all' // 未匹配任何分类
}
```

---

### 3.2 ProductDetail.vue 修改

#### 3.2.1 新增 TypeScript 接口

```typescript
interface ProductResponse {
  code: number
  message: string
  data: ProductDetail
}

interface ProductDetail {
  id: number
  name: map[string]string
  description: map[string]string
  original_price: number
  seckill_price?: number
  stock_status: string
  stock: number
  images: string[]
  activity_type?: string
  activity_end_time?: string
}
```

#### 3.2.2 组件状态

```typescript
const state = reactive({
  product: null as ProductDetail | null,
  loading: true,
  error: null as string | null,
  quantity: 1
})
```

#### 3.2.3 API 调用函数

```typescript
async function fetchProduct() {
  const productId = route.params.id
  state.loading = true
  state.error = null
  
  try {
    const response = await api.get<ProductResponse>(`/api/product/${productId}`)
    
    if (response.data.code === 0) {
      state.product = response.data.data
    } else {
      state.error = '商品不存在'
    }
  } catch (error) {
    state.error = '加载失败，请重试'
    console.error('Failed to fetch product:', error)
  } finally {
    state.loading = false
  }
}
```

---

### 3.3 后端 API 修改

#### 3.3.1 问题分析

当前 `GET /api/menu` 接口只返回ID 1-4的商品：

```go
// menu.go - GetMenu 方法
products, err := h.productRepo.GetByIDs([]int{1, 2, 3, 4})  // ❌ 只返回4个商品
```

#### 3.3.2 修改方案

在 `ProductRepository` 中添加 `ListActive()` 方法：

```go
// repository/product.go

// ListActive 获取所有活跃商品（用于顾客端菜单）
func (r *ProductRepository) ListActive() ([]*model.Product, error) {
	query := `
		SELECT id, name, description, original_price, seckill_price,
			stock_status, activity_type, activity_end_time, stock, images
		FROM products WHERE is_active = TRUE
		ORDER BY id ASC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}
	defer rows.Close()

	return scanProducts(rows)
}
```

修改 `GetMenu` 处理器：

```go
// handler/menu.go - GetMenu 方法

// GetMenu 返回菜单列表（顾客端）
func (h *MenuHandler) GetMenu(c *gin.Context) {
	if h.productRepo != nil {
		products, err := h.productRepo.ListActive()  // ✅ 获取所有活跃商品
		if err == nil && len(products) > 0 {
			menuItems := make([]model.MenuItem, len(products))
			for i, p := range products {
				imageURL := ""
				if len(p.Images) > 0 {
					imageURL = p.Images[0]
				}
				menuItems[i] = model.MenuItem{
					ID:            p.ID,
					Name:          p.Name,
					Description:   p.Description,
					OriginalPrice: p.OriginalPrice,
					SeckillPrice:  p.SeckillPrice,
					StockStatus:   p.StockStatus,
					ImageURL:      imageURL,
				}
			}
			c.JSON(200, gin.H{
				"code":    0,
				"message": "success",
				"data":    menuItems,
			})
			return
		}
	}

	// 如果数据库查询失败，返回错误
	c.JSON(500, gin.H{
		"code":    500,
		"message": "Failed to load menu",
	})
}
```

---

## 4. 数据模型

### 4.1 Product 模型 (后端)

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 商品ID |
| name | JSONB | 多语言名称 {"de": "...", "en": "...", "zh": "..."} |
| description | JSONB | 多语言描述 |
| original_price | DECIMAL(10,2) | 原价 |
| seckill_price | DECIMAL(10,2) | 活动价（可选） |
| stock_status | VARCHAR(32) | 库存状态 |
| activity_type | VARCHAR(32) | 活动类型 |
| stock | INT | 库存数量 |
| images | JSONB | 图片URL数组 |

### 4.2 MenuItem 模型 (API响应)

```json
{
  "id": 1,
  "name": {
    "de": "Lachs Sashimi",
    "en": "Salmon Sashimi",
    "zh": "三文鱼刺身"
  },
  "description": {
    "de": "14 Stück serviert",
    "en": "14 pieces served",
    "zh": "14片装"
  },
  "original_price": 13.90,
  "seckill_price": null,
  "stock_status": "available",
  "image_url": "https://..."
}
```

---

## 5. 错误处理

### 5.1 前端错误处理策略

| 错误类型 | 处理方式 | 用户提示 |
|---------|---------|---------|
| 网络超时 | 10秒超时，显示重试按钮 | "网络连接超时，请重试" |
| 403/401 | 静默处理，显示默认数据 | - |
| 404 | 显示"商品不存在" | "商品不存在或已下架" |
| 500 | 显示重试按钮 | "服务器错误，请重试" |
| 数据为空 | 显示空状态 | "暂无菜品" |

### 5.2 加载状态展示

```vue
<template>
  <!-- 加载中 -->
  <div v-if="loading" class="menu-skeleton">
    <div v-for="n in 6" :key="n" class="skeleton-card">
      <div class="skeleton-image"></div>
      <div class="skeleton-text"></div>
      <div class="skeleton-text short"></div>
    </div>
  </div>
  
  <!-- 错误状态 -->
  <div v-else-if="error" class="error-state">
    <p>{{ error }}</p>
    <button @click="fetchMenu">重试</button>
  </div>
  
  <!-- 空数据状态 -->
  <div v-else-if="items.length === 0" class="empty-state">
    <p>暂无菜品</p>
  </div>
  
  <!-- 正常内容 -->
  <div v-else class="menu-content">
    <!-- ... -->
  </div>
</template>
```

---

## 6. 测试策略

### 6.1 单元测试

| 测试项 | 测试内容 |
|-------|---------|
| 分类映射函数 | 各种菜品名称是否能正确分类 |
| 价格计算 | 原价/活动价显示是否正确 |
| 多语言 | 不同语言设置是否能正确显示 |

### 6.2 集成测试

| 测试场景 | 预期结果 |
|---------|---------|
| 加载菜单 | 正确显示84个菜品 |
| 切换分类 | 只显示对应分类的菜品 |
| 查看商品详情 | 显示商品完整信息 |
| 加入购物车 | 正确添加商品和数量 |
| 网络错误 | 显示错误提示和重试按钮 |

---

## 7. 实施步骤

### Phase 1: 后端API修改
1. 添加 `ProductRepository.ListActive()` 方法
2. 修改 `MenuHandler.GetMenu()` 使用新方法
3. 测试API返回所有活跃商品

### Phase 2: 前端MenuView.vue修改
1. 添加API调用和状态管理
2. 实现分类映射逻辑
3. 添加加载/错误/空数据状态
4. 测试菜单显示功能

### Phase 3: 前端ProductDetail.vue修改
1. 添加API调用和状态管理
2. 更新模板使用动态数据
3. 添加加载/错误状态
4. 测试商品详情功能

### Phase 4: 集成测试
1. 测试完整用户流程
2. 测试错误处理
3. 测试多语言切换
4. 修复发现的问题

---

## 8. 风险与缓解

| 风险 | 可能性 | 影响 | 缓解措施 |
|------|-------|------|---------|
| 后端API性能问题 | 低 | 高 | 添加Redis缓存 |
| 前端加载慢 | 中 | 中 | 添加骨架屏和loading状态 |
| 多语言数据缺失 | 中 | 低 | 添加fallback逻辑 |
| 分类不准确 | 中 | 低 | 持续优化关键词映射 |

---

## 9. 参考资料

- 当前MenuView.vue: `frontend/src/views/MenuView.vue`
- 当前ProductDetail.vue: `frontend/src/views/ProductDetail.vue`
- 后端MenuHandler: `backend/internal/handler/menu.go`
- 后端ProductRepository: `backend/internal/repository/product.go`
- API服务配置: `frontend/src/services/api.ts`
