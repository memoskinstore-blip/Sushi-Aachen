<script setup lang="ts">
import { ref, computed, onMounted, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useCartStore } from '../stores/cart'
import { menuApi, type MenuItem } from '../services/menu'

const { t, locale } = useI18n()
const router = useRouter()
const cartStore = useCartStore()

// ============= Types =============

interface Category {
  id: string
  name: string
  icon: string
  keywords: string[]
}

interface CategorizedItem extends MenuItem {
  displayName: string
  displayDescription: string
  displayPrice: number
  categoryId: string
}

// ============= Category Configuration =============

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

// ============= State =============

const state = reactive({
  menuItems: [] as MenuItem[],
  categorizedItems: [] as CategorizedItem[],
  activeCategory: 'all',
  loading: true,
  error: null as string | null
})

// ============= Computed =============

const currentLocale = computed(() => locale.value)

const filteredItems = computed(() => {
  if (state.activeCategory === 'all') {
    return state.categorizedItems
  }
  return state.categorizedItems.filter(item => item.categoryId === state.activeCategory)
})

// ============= Methods =============

/**
 * 根据商品名称确定分类
 */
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

/**
 * 处理菜品数据，应用分类和语言映射
 */
function processMenuItems(items: MenuItem[]) {
  const currentLang = currentLocale.value
  
  return items.map(item => {
    const name = item.name[currentLang] || item.name['de'] || Object.values(item.name)[0] || ''
    const desc = item.description?.[currentLang] || item.description?.['de'] || Object.values(item.description || {})[0] || ''
    const price = item.seckill_price || item.original_price
    const categoryId = determineCategory(name)
    
    return {
      ...item,
      displayName: name,
      displayDescription: desc,
      displayPrice: price,
      categoryId
    } as CategorizedItem
  })
}

/**
 * 获取菜单数据
 */
async function fetchMenu() {
  state.loading = true
  state.error = null
  
  try {
    const response = await menuApi.getMenu()
    
    if (response.code === 0 && Array.isArray(response.data)) {
      state.menuItems = response.data
      state.categorizedItems = processMenuItems(response.data)
    } else {
      state.error = t('common.error')
    }
  } catch (error) {
    console.error('Failed to fetch menu:', error)
    state.error = t('common.network_error')
  } finally {
    state.loading = false
  }
}

/**
 * 选择分类
 */
function selectCategory(id: string) {
  state.activeCategory = id
}

/**
 * 添加到购物车
 */
function addToCart(item: CategorizedItem) {
  if (item.stock_status === 'sold_out') {
    alert(t('product.sold_out'))
    return
  }
  
  cartStore.addItem({
    productId: item.id,
    name: item.displayName,
    price: item.displayPrice,
    imageUrl: item.image_url
  })
  
  // 简单的成功提示（可以使用Toast组件替代）
  alert(t('app.added_to_cart'))
}

function goBack() {
  router.back()
}

// ============= Lifecycle =============

onMounted(() => {
  fetchMenu()
})
</script>

<template>
  <div class="menu-view">
    <!-- 顶部导航 -->
    <header class="menu-header">
      <button @click="goBack" class="back-btn">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
          <polyline points="15 18 9 12 15 6"></polyline>
        </svg>
      </button>
      <h1 class="page-title">{{ t('nav.menu') }}</h1>
      <div class="header-right">
        <button class="icon-btn search-btn">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="11" cy="11" r="8"></circle>
            <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
          </svg>
        </button>
      </div>
    </header>

    <div class="menu-content">
      <!-- 分类滑动条 -->
      <div class="category-wrapper">
        <div class="category-scroll">
          <button 
            v-for="cat in CATEGORIES" 
            :key="cat.id"
            class="category-btn"
            :class="{ active: state.activeCategory === cat.id }"
            @click="selectCategory(cat.id)"
          >
            <span class="cat-icon">{{ cat.icon }}</span>
            <span class="cat-name">{{ cat.name }}</span>
          </button>
        </div>
      </div>

      <!-- 加载状态 - 骨架屏 -->
      <div v-if="state.loading" class="product-grid">
        <div v-for="n in 6" :key="n" class="menu-card skeleton">
          <div class="card-media">
            <div class="skeleton-image"></div>
          </div>
          <div class="card-body">
            <div class="skeleton-text"></div>
            <div class="skeleton-text short"></div>
          </div>
        </div>
      </div>

      <!-- 错误状态 -->
      <div v-else-if="state.error" class="error-state">
        <p>{{ state.error }}</p>
        <button @click="fetchMenu" class="retry-btn">{{ t('common.retry') }}</button>
      </div>

      <!-- 空数据状态 -->
      <div v-else-if="filteredItems.length === 0" class="empty-state">
        <p>{{ t('common.no_results') }}</p>
      </div>

      <!-- 商品网格 -->
      <div v-else class="product-grid">
        <div 
          v-for="item in filteredItems" 
          :key="item.id" 
          class="menu-card"
          :class="{ 'sold-out': item.stock_status === 'sold_out' }"
          @click="router.push(`/product/${item.id}`)"
        >
          <div class="card-media">
            <img 
              :src="item.image_url || '/images/concept/promo1.png'" 
              :alt="item.displayName" 
              class="product-img" 
            />
            <span v-if="item.stock_status === 'sold_out'" class="sold-out-badge">
              {{ t('product.sold_out') }}
            </span>
          </div>

          <div class="card-body">
            <h3 class="product-name">{{ item.displayName }}</h3>
            <p class="product-description">{{ item.displayDescription }}</p>
            
            <div class="card-footer">
              <span class="product-price">€{{ item.displayPrice.toFixed(2) }}</span>
              <button 
                class="add-cart-btn"
                :disabled="item.stock_status === 'sold_out'"
                @click.stop="addToCart(item)"
              >
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3">
                  <line x1="12" y1="5" x2="12" y2="19"></line>
                  <line x1="5" y1="12" x2="19" y2="12"></line>
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.menu-view {
  background-color: #050505;
  min-height: 100vh;
  color: #fff;
  padding-bottom: 100px;
  font-family: 'Inter', sans-serif;
}

/* ========== 头部导航 ========== */
.menu-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px;
  position: sticky;
  top: 0;
  background: rgba(5, 5, 5, 0.8);
  backdrop-filter: blur(10px);
  z-index: 100;
}

.back-btn, .icon-btn {
  background: none;
  border: none;
  color: var(--color-gold);
  cursor: pointer;
  padding: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.page-title {
  font-family: 'Playfair Display', serif;
  font-size: 20px;
  letter-spacing: 0.05em;
  color: var(--color-gold);
  margin: 0;
}

.header-right {
  display: flex;
  gap: 8px;
}

/* ========== 分类标签 ========== */
.category-wrapper {
  padding: 10px 0 20px;
}

.category-scroll {
  display: flex;
  gap: 12px;
  padding: 0 20px;
  overflow-x: auto;
}

.category-scroll::-webkit-scrollbar { display: none; }

.category-btn {
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 25px;
  padding: 10px 20px;
  display: flex;
  align-items: center;
  gap: 8px;
  color: #666;
  white-space: nowrap;
  transition: all 0.3s ease;
  cursor: pointer;
}

.category-btn.active {
  background: var(--gradient-gold);
  color: #000;
  border: none;
  box-shadow: 0 4px 15px rgba(212, 175, 55, 0.3);
}

.cat-icon { font-size: 16px; }
.cat-name { 
  font-size: 12px; 
  font-weight: 700; 
  text-transform: uppercase; 
  letter-spacing: 0.1em;
}

/* ========== 商品网格 ========== */
.product-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
  padding: 0 20px;
}

.menu-card {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 20px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  transition: all 0.3s ease;
  cursor: pointer;
}

.menu-card:hover {
  border-color: rgba(212, 175, 55, 0.3);
  transform: translateY(-4px);
}

.menu-card.sold-out {
  opacity: 0.6;
}

.card-media {
  height: 140px;
  background: radial-gradient(circle, rgba(212, 175, 55, 0.05) 0%, transparent 70%);
  padding: 15px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.product-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.sold-out-badge {
  position: absolute;
  top: 8px;
  right: 8px;
  background: rgba(244, 67, 54, 0.9);
  color: white;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 700;
}

.card-body {
  padding: 12px 16px 16px;
}

.product-name {
  font-family: 'Playfair Display', serif;
  font-size: 14px;
  font-weight: 700;
  color: #fff;
  margin-bottom: 4px;
  line-height: 1.2;
  height: 34px;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.product-description {
  font-size: 11px;
  color: #666;
  margin-bottom: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.product-price {
  font-weight: 700;
  font-size: 16px;
  color: var(--color-gold);
}

.add-cart-btn {
  background: var(--color-gold);
  border: none;
  width: 28px;
  height: 28px;
  border-radius: 8px;
  color: #000;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s ease;
}

.add-cart-btn:hover:not(:disabled) {
  transform: scale(1.1);
}

.add-cart-btn:disabled {
  background: #444;
  cursor: not-allowed;
}

/* ========== 骨架屏样式 ========== */
.skeleton .skeleton-image {
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, #1a1a1a 25%, #2a2a2a 50%, #1a1a1a 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  border-radius: 8px;
}

.skeleton .skeleton-text {
  height: 14px;
  background: #1a1a1a;
  border-radius: 4px;
  margin-bottom: 8px;
}

.skeleton .skeleton-text.short {
  width: 60%;
  height: 12px;
}

@keyframes shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}

/* ========== 错误和空状态 ========== */
.error-state, .empty-state {
  text-align: center;
  padding: 60px 20px;
  color: #666;
}

.error-state p, .empty-state p {
  margin-bottom: 16px;
}

.retry-btn {
  background: var(--color-gold);
  border: none;
  padding: 12px 24px;
  border-radius: 8px;
  color: #000;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.3s ease;
}

.retry-btn:hover {
  transform: scale(1.05);
}
</style>