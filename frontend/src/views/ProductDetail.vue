<script setup lang="ts">
import { ref, computed, onMounted, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useCartStore } from '../stores/cart'
import { menuApi, type ProductDetail } from '../services/menu'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const cartStore = useCartStore()

// ============= State =============

interface ProductState {
  product: ProductDetail | null
  loading: boolean
  error: string | null
}

const state = reactive<ProductState>({
  product: null,
  loading: true,
  error: null
})

const quantity = ref(1)

// ============= Computed =============

const currentLocale = computed(() => locale.value)

const displayName = computed(() => {
  if (!state.product) return ''
  return state.product.name[currentLocale.value] || 
         state.product.name['de'] || 
         Object.values(state.product.name)[0] || ''
})

const displayDescription = computed(() => {
  if (!state.product) return ''
  return state.product.description?.[currentLocale.value] || 
         state.product.description?.['de'] || 
         Object.values(state.product.description || {})[0] || ''
})

const displayPrice = computed(() => {
  if (!state.product) return 0
  return state.product.seckill_price || state.product.original_price
})

const displayOriginalPrice = computed(() => {
  if (!state.product || !state.product.seckill_price) return null
  return state.product.original_price
})

const displayImage = computed(() => {
  if (!state.product) return ''
  return state.product.image_url || state.product.images?.[0] || ''
})

const totalPrice = computed(() => {
  return (displayPrice.value * quantity.value).toFixed(2)
})

const isSoldOut = computed(() => {
  return state.product?.stock_status === 'sold_out'
})

const badge = computed(() => {
  // 根据活动类型返回徽章
  if (!state.product?.activity_type) return null
  switch (state.product.activity_type) {
    case 'seckill': return 'seckill'
    case 'groupbuy': return 'groupbuy'
    default: return null
  }
})

// ============= Methods =============

async function fetchProduct() {
  const productId = parseInt(route.params.id as string)
  
  state.loading = true
  state.error = null
  
  try {
    const response = await menuApi.getProduct(productId)
    
    if (response.code === 0 && response.data) {
      state.product = response.data
    } else {
      state.error = t('common.error')
    }
  } catch (error) {
    console.error('Failed to fetch product:', error)
    state.error = t('common.network_error')
  } finally {
    state.loading = false
  }
}

function addToCart() {
  if (!state.product || isSoldOut.value) return
  
  cartStore.addItem({
    productId: state.product.id,
    name: displayName.value,
    price: displayPrice.value,
    imageUrl: displayImage.value
  }, quantity.value)
  
  quantity.value = 1
  alert(t('app.added_to_cart'))
}

function goBack() {
  router.back()
}

// ============= Lifecycle =============

onMounted(() => {
  fetchProduct()
})
</script>

<template>
  <div class="product-page">
    <!-- 加载状态 -->
    <div v-if="state.loading" class="loading-state">
      <div class="loading-media"></div>
      <div class="loading-content">
        <div class="skeleton-title"></div>
        <div class="skeleton-text"></div>
        <div class="skeleton-text short"></div>
      </div>
    </div>

    <!-- 错误状态 -->
    <div v-else-if="state.error" class="error-state">
      <p>{{ state.error }}</p>
      <button @click="fetchProduct" class="retry-btn">{{ t('common.retry') }}</button>
    </div>

    <!-- 商品内容 -->
    <template v-else-if="state.product">
      <!-- 顶部沉浸式图片 -->
      <div class="product-media">
        <img :src="displayImage" :alt="displayName" class="main-img" />
        <div class="media-overlay"></div>
        
        <button @click="goBack" class="back-btn">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
            <polyline points="15 18 9 12 15 6"></polyline>
          </svg>
        </button>

        <div v-if="badge" class="premium-badge">
          {{ t(`app.badge_${badge}`) }}
        </div>
        
        <div v-if="isSoldOut" class="sold-out-overlay">
          {{ t('product.sold_out') }}
        </div>
      </div>

      <!-- 内容区域 -->
      <div class="detail-container">
        <div class="content-body">
          <div class="header-section">
            <span class="category-tag">{{ t('nav.menu') }}</span>
            <h1 class="product-title">{{ displayName }}</h1>
            
            <div class="rating-row">
              <span class="stars">★★★★★</span>
              <span class="score">4.8</span>
              <span class="reviews">(128 {{ t('common.reviews') }})</span>
            </div>
          </div>

          <p class="description">{{ displayDescription }}</p>

          <div class="meta-grid">
            <div class="meta-box">
              <span class="meta-label">{{ t('common.prep_time') }}</span>
              <span class="meta-value">⏱️ 10-15 {{ t('common.minutes') }}</span>
            </div>
            <div class="meta-box">
              <span class="meta-label">{{ t('common.calories') }}</span>
              <span class="meta-value">🔥 -- kcal</span>
            </div>
          </div>
        </div>

        <!-- 底部操作栏 -->
        <footer class="detail-footer">
          <div class="price-box">
            <span class="price-label">{{ t('common.total_price') }}</span>
            <div class="price-row">
              <span class="current-price">€{{ totalPrice }}</span>
              <span v-if="displayOriginalPrice" class="original-price">
                €{{ displayOriginalPrice.toFixed(2) }}
              </span>
            </div>
          </div>

          <div class="action-bar">
            <div class="qty-selector">
              <button 
                class="qty-btn" 
                @click="quantity = Math.max(1, quantity - 1)"
                :disabled="quantity <= 1"
              >−</button>
              <span class="qty-num">{{ quantity }}</span>
              <button class="qty-btn" @click="quantity++">+</button>
            </div>

            <button 
              class="buy-now-btn" 
              @click="addToCart"
              :disabled="isSoldOut"
            >
              {{ isSoldOut ? t('product.sold_out') : t('app.add_to_cart') }}
            </button>
          </div>
        </footer>
      </div>
    </template>

    <!-- 空状态 -->
    <div v-else class="empty-state">
      <p>{{ t('product.not_found') }}</p>
      <button @click="goBack" class="retry-btn">{{ t('common.back') }}</button>
    </div>
  </div>
</template>

<style scoped>
.product-page {
  background-color: #050505;
  min-height: 100vh;
  color: #fff;
  padding-bottom: 150px;
  font-family: 'Inter', sans-serif;
}

/* ========== 图片区域 ========== */
.product-media {
  position: relative;
  height: 45vh;
  width: 100%;
  overflow: hidden;
  background: radial-gradient(circle at center, #1a1a1a 0%, #050505 100%);
}

.main-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  padding: 40px;
}

.media-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(to bottom, transparent 60%, #050505 100%);
}

.back-btn {
  position: absolute;
  top: 40px;
  left: 20px;
  width: 44px;
  height: 44px;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(10px);
  border: 1px solid rgba(212, 175, 55, 0.3);
  color: var(--color-gold);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  z-index: 10;
}

.premium-badge {
  position: absolute;
  bottom: 30px;
  right: 20px;
  background: var(--gradient-gold);
  color: #000;
  padding: 6px 16px;
  border-radius: 12px;
  font-size: 11px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  z-index: 10;
}

.sold-out-overlay {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  background: rgba(244, 67, 54, 0.9);
  color: white;
  padding: 16px 32px;
  border-radius: 12px;
  font-size: 18px;
  font-weight: 700;
  z-index: 10;
}

/* ========== 内容区域 ========== */
.detail-container {
  padding: 0 24px;
}

.header-section {
  margin-bottom: 24px;
}

.category-tag {
  color: var(--color-gold);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.2em;
  text-transform: uppercase;
  display: block;
  margin-bottom: 8px;
}

.product-title {
  font-family: 'Playfair Display', serif;
  font-size: 32px;
  color: #fff;
  margin-bottom: 12px;
}

.rating-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.stars { color: var(--color-gold); font-size: 14px; }
.score { font-weight: 700; font-size: 14px; }
.reviews { color: #666; font-size: 12px; }

.description {
  color: #aaa;
  line-height: 1.8;
  font-size: 14px;
  margin-bottom: 32px;
}

.meta-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.meta-box {
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.05);
  padding: 16px;
  border-radius: 16px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.meta-label { font-size: 10px; color: #666; text-transform: uppercase; letter-spacing: 0.1em; }
.meta-value { font-size: 14px; font-weight: 600; color: #fff; }

/* ========== 底部栏 ========== */
.detail-footer {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: rgba(10, 10, 10, 0.9);
  backdrop-filter: blur(20px);
  padding: 20px 24px 40px;
  border-top: 1px solid rgba(212, 175, 55, 0.1);
  display: flex;
  flex-direction: column;
  gap: 20px;
  z-index: 1000;
}

.price-box {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.price-label { font-size: 12px; color: #666; }

.price-row { display: flex; align-items: baseline; gap: 8px; }
.current-price { font-size: 28px; font-weight: 300; color: var(--color-gold); }
.original-price { font-size: 14px; color: #444; text-decoration: line-through; }

.action-bar {
  display: flex;
  gap: 16px;
}

.qty-selector {
  display: flex;
  align-items: center;
  background: #111;
  border: 1px solid #222;
  border-radius: 30px;
  padding: 4px;
}

.qty-btn {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  border: none;
  background: transparent;
  color: #fff;
  font-size: 20px;
  cursor: pointer;
}

.qty-btn:disabled {
  color: #444;
  cursor: not-allowed;
}

.qty-num {
  min-width: 40px;
  text-align: center;
  font-weight: 700;
  font-size: 16px;
}

.buy-now-btn {
  flex: 1;
  background: var(--gradient-gold);
  border: none;
  border-radius: 30px;
  color: #000;
  font-weight: 800;
  font-size: 14px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  cursor: pointer;
  transition: all 0.3s ease;
}

.buy-now-btn:disabled {
  background: #444;
  cursor: not-allowed;
}

.buy-now-btn:active:not(:disabled) {
  transform: scale(0.98);
}

/* ========== 加载骨架屏 ========== */
.loading-state {
  padding: 0 24px;
}

.loading-media {
  height: 45vh;
  background: linear-gradient(90deg, #1a1a1a 25%, #2a2a2a 50%, #1a1a1a 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}

.loading-content {
  padding-top: 24px;
}

.skeleton-title {
  height: 40px;
  background: #1a1a1a;
  border-radius: 8px;
  margin-bottom: 16px;
}

.skeleton-text {
  height: 16px;
  background: #1a1a1a;
  border-radius: 4px;
  margin-bottom: 8px;
}

.skeleton-text.short {
  width: 60%;
}

@keyframes shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}

/* ========== 错误和空状态 ========== */
.error-state, .empty-state {
  text-align: center;
  padding: 100px 20px;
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
}
</style>