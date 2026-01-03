# 顾客端菜单API集成 - 实施任务列表

## 任务概览

| 阶段 | 任务数 | 说明 |
|------|-------|------|
| Phase 1: 后端API修改 | 2 | 添加ListActive方法，修改GetMenu |
| Phase 2: 前端API服务 | 1 | 创建菜单API调用服务 |
| Phase 3: 菜单页面修改 | 6 | MenuView.vue完整API集成 |
| Phase 4: 详情页修改 | 4 | ProductDetail.vue API集成 |
| Phase 5: 测试验证 | 2 | 单元测试和功能验证 |

---

## Phase 1: 后端API修改

### 1.1 添加 ProductRepository.ListActive() 方法
- **文件**: `backend/internal/repository/product.go`
- **说明**: 添加新方法获取所有活跃商品
- **需求**: REQ-001, REQ-013

实现 `ListActive()` 方法，返回所有 `is_active=TRUE` 的商品，按ID升序排列。

```go
// ListActive 获取所有活跃商品（用于顾客端菜单）
func (r *ProductRepository) ListActive() ([]*model.Product, error) {
    query := `
        SELECT id, name, description, original_price, seckill_price,
            stock_status, activity_type, activity_end_time, stock, images
        FROM products WHERE is_active = TRUE
        ORDER BY id ASC
    `
    // 实现查询逻辑
}
```

### 1.2 修改 MenuHandler.GetMenu() 方法
- **文件**: `backend/internal/handler/menu.go`
- **说明**: 使用 `ListActive()` 替代 `GetByIDs([]int{1,2,3,4})`
- **需求**: REQ-001, REQ-013

修改 `GetMenu` 函数，调用 `productRepo.ListActive()` 获取所有活跃商品。

---

## Phase 2: 前端API服务

### 2.1 创建菜单API调用服务
- **文件**: `frontend/src/services/menu.ts`
- **说明**: 创建专门的菜单API服务模块
- **需求**: REQ-001, REQ-006

创建 `menuApi` 对象，包含以下方法：
- `getMenu(): Promise<MenuResponse>` - 获取菜单列表
- `getProduct(id: number): Promise<ProductResponse>` - 获取商品详情

导出类型定义：`MenuItem`, `ProductDetail`, `MenuResponse`, `ProductResponse`

---

## Phase 3: 菜单页面修改

### 3.1 添加分类配置
- **文件**: `frontend/src/views/MenuView.vue`
- **说明**: 定义14个分类的配置信息
- **需求**: REQ-009, REQ-010

在 `<script setup>` 中添加 `CATEGORIES` 常量数组，包含分类ID、名称、图标和关键词。

### 3.2 添加响应式状态
- **文件**: `frontend/src/views/MenuView.vue`
- **说明**: 添加菜单数据、加载状态、错误状态等响应式变量
- **需求**: REQ-004, REQ-005

添加以下状态变量：
- `menuItems` - 原始菜单数据
- `categorizedItems` - 分类后的菜单数据
- `activeCategory` - 当前选中的分类
- `loading` - 加载状态
- `error` - 错误信息

### 3.3 实现分类映射函数
- **文件**: `frontend/src/views/MenuView.vue`
- **说明**: 根据菜品名称自动分类
- **需求**: REQ-003, REQ-009

实现 `determineCategory(itemName: string): string` 函数，根据关键词匹配返回分类ID。

### 3.4 实现API调用函数
- **文件**: `frontend/src/views/MenuView.vue`
- **说明**: 调用后端API获取菜单数据
- **需求**: REQ-001, REQ-004

实现 `fetchMenu()` 函数：
- 调用 `menuApi.getMenu()`
- 处理加载状态
- 错误处理
- 调用分类映射

### 3.5 修改模板渲染逻辑
- **文件**: `frontend/src/views/MenuView.vue`
- **说明**: 根据状态显示不同内容
- **需求**: REQ-002, REQ-004, REQ-005

修改模板：
- 加载状态：显示骨架屏
- 错误状态：显示错误信息和重试按钮
- 空数据：显示"暂无菜品"
- 正常状态：显示菜单列表

### 3.6 修改加入购物车逻辑
- **文件**: `frontend/src/views/MenuView.vue`
- **说明**: 使用动态数据添加购物车
- **需求**: REQ-005

修改 `addToCart(item)` 函数，使用 `item.displayName`, `item.displayPrice` 等动态字段。

---

## Phase 4: 商品详情页修改

### 4.1 添加响应式状态
- **文件**: `frontend/src/views/ProductDetail.vue`
- **说明**: 添加商品数据和状态变量
- **需求**: REQ-006, REQ-007

添加状态变量：
- `product` - 商品详情数据
- `loading` - 加载状态
- `error` - 错误信息
- `quantity` - 数量

### 4.2 实现API调用函数
- **文件**: `frontend/src/views/ProductDetail.vue`
- **说明**: 调用API获取商品详情
- **需求**: REQ-006, REQ-004

实现 `fetchProduct()` 函数：
- 从路由参数获取ID
- 调用 `menuApi.getProduct(id)`
- 处理加载和错误状态

### 4.3 修改模板使用动态数据
- **文件**: `frontend/src/views/ProductDetail.vue`
- **说明**: 使用API返回的数据渲染页面
- **需求**: REQ-007, REQ-008

修改模板显示：
- 商品名称：使用 `product.name[locale]`
- 商品描述：使用 `product.description[locale]`
- 价格：显示 `product.seckill_price || product.original_price`
- 库存状态：显示 `product.stock_status`
- 售罄商品禁用添加按钮

### 4.4 修改添加购物车逻辑
- **文件**: `frontend/src/views/ProductDetail.vue`
- **说明**: 使用动态商品数据
- **需求**: REQ-008

修改 `addToCart()` 函数，使用 `product.id`, `product.name[locale]`, `product.price` 等字段。

---

## Phase 5: 测试验证

### 5.1 创建单元测试
- **文件**: `frontend/src/views/__tests__/MenuView.spec.ts`
- **说明**: 测试分类映射函数和API调用
- **需求**: 全覆盖

创建测试用例：
- `determineCategory` 函数测试（各分类关键词）
- `fetchMenu` 成功/失败场景测试
- `fetchProduct` 成功/失败场景测试

### 5.2 功能验证清单
- [ ] 后端 `GET /api/menu` 返回所有84个菜品
- [ ] 前端菜单页面正确显示菜品列表
- [ ] 分类切换功能正常
- [ ] 商品详情页正确显示
- [ ] 加入购物车功能正常
- [ ] 加载状态显示正确
- [ ] 错误状态显示正确
- [ ] 售罄商品处理正确
- [ ] 多语言切换正确显示

---

## 实施顺序

1. **Phase 1** (后端) → 2. **Phase 2** (API服务) → 3. **Phase 3** (菜单页) → 4. **Phase 4** (详情页) → 5. **Phase 5** (测试)

每个Phase完成后应运行后端/前端构建确保无编译错误。

---

## 依赖关系

- Phase 1 是后续所有工作的前提
- Phase 2 依赖 Phase 1 的API修改
- Phase 3 依赖 Phase 2 的API服务
- Phase 4 独立于 Phase 3，可以并行
- Phase 5 依赖所有前期工作完成
