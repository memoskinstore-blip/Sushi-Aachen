<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useCartStore } from '../stores/cart'
import api from '../services/api'

const { t, locale } = useI18n()
const router = useRouter()
const cartStore = useCartStore()

const activeSection = ref('seckill')
const currentSeckillIndex = ref(0)
const seckillLoading = ref(false)

function nextItem() {
  if (seckillItems.value.length > 0) {
    currentSeckillIndex.value = (currentSeckillIndex.value + 1) % seckillItems.value.length
  }
}

const displaySeckillItems = computed<BaseItem[]>(() => {
  const item = seckillItems.value[currentSeckillIndex.value]
  return item ? [item as BaseItem] : []
})

interface BaseItem {
  id: number
  name: string
  nameEn: string
  price: number
  originalPrice: number
  discount: number
  image: string
  bgColor: string
  stock?: number
  activityEndTime?: string
}

interface GroupBuyItem extends BaseItem {
  people: number
  needed: number
}

type ProductItem = BaseItem | GroupBuyItem

function isGroupBuyItem(item: ProductItem): item is GroupBuyItem {
  return 'people' in item && 'needed' in item
}

const seckillItems = ref<BaseItem[]>([])

async function fetchSeckillProducts() {
  seckillLoading.value = true
  try {
    const response = await api.get('/api/seckill/list')
    if (response.data && response.data.products) {
      seckillItems.value = response.data.products.map((p: any) => ({
        id: p.id,
        name: p.name[locale.value] || p.name['zh'] || 'Unknown',
        nameEn: p.name['en'] || p.name['zh'] || 'Unknown',
        price: p.seckill_price || p.original_price,
        originalPrice: p.original_price,
        discount: p.seckill_price ? Math.round((1 - p.seckill_price / p.original_price) * 100) : 0,
        image: p.images?.[0] || '/images/concept/promo1.png',
        bgColor: '#FFD1D1',
        stock: p.stock,
        activityEndTime: p.activity_end_time
      }))
    }
  } catch (e) {
    console.error('Failed to fetch seckill products:', e)
  } finally {
    seckillLoading.value = false
  }
}

const groupBuyItems = ref<GroupBuyItem[]>([
  {
    id: 101,
    name: 'Deluxe Platter',
    nameEn: 'Deluxe Platter',
    price: 29.90,
    originalPrice: 49.90,
    discount: 40,
    people: 8,
    needed: 10,
    image: '/images/concept/platter.png',
    bgColor: '#E6E6FA'
  },
  {
    id: 102,
    name: 'Salmon Set',
    nameEn: 'Salmon Set',
    price: 22.90,
    originalPrice: 38.90,
    discount: 41,
    people: 5,
    needed: 8,
    image: '/images/concept/nigiri.png',
    bgColor: '#FFF8E7'
  }
])

const currentItems = computed<ProductItem[]>(() => {
  return activeSection.value === 'seckill' ? seckillItems.value : groupBuyItems.value
})

function formatPrice(price: number): string {
  return price.toFixed(2).replace('.', ',')
}

function goToGroupBuy() {
  router.push('/group')
}

function goToCart() {
  router.push('/cart')
}

function addToCart(item: any) {
  cartStore.addItem({
    productId: item.id,
    name: item.name,
    price: item.price,
    imageUrl: item.image
  })
}

onMounted(() => {
  fetchSeckillProducts()
})
</script>

<template>
  <div class="home">
    <main class="main-content" style="margin-top: 80px;">
      <div class="section-tabs">
        <button 
          class="tab-btn" 
          :class="{ active: activeSection === 'seckill' }"
          @click="activeSection = 'seckill'"
        >
          {{ t('app.seckill_title') }}
        </button>
        <button 
          class="tab-btn" 
          :class="{ active: activeSection === 'group' }"
          @click="activeSection = 'group'"
        >
          {{ t('app.groupbuy_title') }}
        </button>
      </div>

      <div v-if="activeSection === 'seckill'" class="seckill-featured">
        <div v-if="seckillLoading" class="loading-container">
          <div class="spinner"></div>
        </div>
        <div v-else-if="seckillItems.length === 0" class="no-products">
          <p>{{ t('common.no_results') }}</p>
        </div>
        <div v-else v-for="item in displaySeckillItems" :key="item.id" class="full-card">
          <div class="card-media">
            <img :src="item.image" :alt="item.name" />
            <div class="back-link">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <polyline points="15 18 9 12 15 6"></polyline>
              </svg>
            </div>
            <div v-if="item.stock !== undefined" class="stock-badge">
              {{ t('product.stock') }}: {{ item.stock }}
            </div>
          </div>
          
          <div class="card-content">
            <h2 class="featured-title">LIMITED EDITION</h2>
            <h3 class="featured-name">{{ item.nameEn }}</h3>
            <div class="featured-price">€{{ formatPrice(item.price) }}</div>
            <div v-if="item.originalPrice > item.price" class="original-price-display">
              <span class="strike-through">€{{ formatPrice(item.originalPrice) }}</span>
              <span class="discount-badge">-{{ item.discount }}%</span>
            </div>
            
            <div class="progress-container">
              <div class="gold-progress">
                <div class="fill" :style="{ width: '60%' }"></div>
              </div>
              <div class="progress-label">SECKILL PROGRESS</div>
            </div>

            <div class="action-group">
              <button class="join-btn" @click="addToCart(item)">BUY NOW</button>
              <button class="buy-btn" @click="nextItem">NEXT</button>
            </div>

            <div class="lang-switcher-inline">
              <button class="lang-item" :class="{ active: locale === 'zh' }" @click="locale = 'zh'">CN</button>
              <span class="sep">|</span>
              <button class="lang-item" :class="{ active: locale === 'en' }" @click="locale = 'en'">EN</button>
              <span class="sep">|</span>
              <button class="lang-item" :class="{ active: locale === 'de' }" @click="locale = 'de'">DE</button>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="groupbuy-club">
        <div class="countdown-banner">
          <div class="banner-media">
            <img src="/images/concept/platter.png" alt="Featured" />
            <div class="banner-overlay">
              <span class="deal-tag">SECKILL DEALS</span>
              <div class="timer">
                <div class="timer-unit">01<span>:</span></div>
                <div class="timer-unit">07<span>:</span></div>
                <div class="timer-unit">39<span>:</span></div>
                <div class="timer-unit">58</div>
              </div>
            </div>
          </div>
        </div>

        <div class="club-list">
          <div v-for="item in groupBuyItems" :key="item.id" class="club-card">
            <div class="club-card-progress">
              <div class="gold-progress">
                <div class="fill" :style="{ width: `${(item.people / item.needed) * 100}%` }"></div>
              </div>
              <span class="claim-text">GROUP BUY: {{ Math.round((item.people / item.needed) * 100) }}% CLAIMED</span>
            </div>
            
            <div class="club-card-body">
              <div class="club-card-info">
                <h4>{{ item.name }}</h4>
                <p>Premium Product</p>
              </div>
              <button class="club-join-btn" @click="addToCart(item)">JOIN NOW</button>
            </div>
          </div>
        </div>
      </div>

      <div class="more-section-premium">
        <button class="gold-outline-btn" @click="goToGroupBuy">
          <span>{{ t('app.more_discounts') }}</span>
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <line x1="5" y1="12" x2="19" y2="12"></line>
            <polyline points="12 5 19 12 12 19"></polyline>
          </svg>
        </button>
      </div>
    </main>
  </div>
</template>

<style scoped>
.home {
  background-color: #050505;
  min-height: 100vh;
  color: var(--color-white);
  padding-bottom: 90px;
  font-family: 'Inter', sans-serif;
}

.section-tabs {
  display: flex;
  justify-content: center;
  gap: 30px;
  padding: 20px 0;
  border-bottom: 1px solid rgba(212, 175, 55, 0.1);
}

.tab-btn {
  background: none;
  border: none;
  color: #999;
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.1em;
  cursor: pointer;
  position: relative;
  padding-bottom: 8px;
}

.tab-btn.active {
  color: var(--color-gold);
}

.tab-btn.active::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 50%;
  transform: translateX(-50%);
  width: 4px;
  height: 4px;
  background: var(--color-gold);
  border-radius: 50%;
}

.seckill-featured {
  padding: 20px;
}

.loading-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
}

.spinner {
  width: 40px;
  height: 40px;
  border: 3px solid rgba(212, 175, 55, 0.3);
  border-top-color: var(--color-gold);
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.no-products {
  text-align: center;
  padding: 60px 20px;
  color: #999;
}

.full-card {
  background: #000;
  border-radius: 30px;
  overflow: hidden;
  border: 1px solid rgba(212, 175, 55, 0.2);
  margin-bottom: 30px;
}

.card-media {
  position: relative;
  height: 380px;
}

.card-media img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.back-link {
  position: absolute;
  top: 20px;
  left: 20px;
  color: var(--color-gold);
}

.stock-badge {
  position: absolute;
  top: 20px;
  right: 20px;
  background: rgba(212, 175, 55, 0.9);
  color: #000;
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: 600;
}

.card-content {
  padding: 24px 20px;
  text-align: center;
}

.featured-title {
  font-size: 16px;
  letter-spacing: 0.15em;
  color: var(--color-gold);
  margin-bottom: 10px;
}

.featured-name {
  font-family: 'Playfair Display', serif;
  font-size: 22px;
  color: var(--color-white);
  margin-bottom: 15px;
}

.featured-price {
  font-size: 28px;
  font-weight: 300;
  color: var(--color-gold);
  margin-bottom: 10px;
}

.original-price-display {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  margin-bottom: 20px;
}

.strike-through {
  text-decoration: line-through;
  color: #888;
  font-size: 14px;
}

.discount-badge {
  background: var(--color-gold);
  color: #000;
  padding: 4px 10px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 700;
}

.progress-container {
  margin-bottom: 30px;
}

.gold-progress {
  height: 6px;
  background: #222;
  border-radius: 3px;
  margin-bottom: 10px;
  overflow: hidden;
}

.gold-progress .fill {
  height: 100%;
  background: var(--gradient-gold);
}

.progress-label {
  font-size: 10px;
  letter-spacing: 0.1em;
  color: #AAAAAA;
}

.action-group {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.join-btn, .buy-btn {
  width: 100%;
  padding: 16px;
  border-radius: 30px;
  font-weight: 700;
  letter-spacing: 0.1em;
  cursor: pointer;
  transition: all 0.3s ease;
}

.join-btn {
  background: var(--gradient-gold);
  border: none;
  color: #000;
}

.buy-btn {
  background: #111;
  border: 1px solid #333;
  color: #CCCCCC;
}

.lang-switcher-inline {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 12px;
  margin-top: 24px;
}

.lang-item {
  background: none;
  border: none;
  color: #888;
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
}

.lang-item.active {
  color: var(--color-gold);
}

.sep {
  color: #222;
  font-size: 10px;
}

.groupbuy-club {
  padding: 0 20px;
}

.countdown-banner {
  border-radius: 20px;
  overflow: hidden;
  margin: 20px 0;
  border: 1px solid rgba(212, 175, 55, 0.1);
}

.banner-media {
  position: relative;
  height: 200px;
}

.banner-media img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.banner-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 20px;
  background: linear-gradient(to top, rgba(0,0,0,0.9), transparent);
  text-align: center;
}

.deal-tag {
  font-size: 14px;
  letter-spacing: 0.1em;
  color: var(--color-gold);
  display: block;
  margin-bottom: 10px;
}

.timer {
  display: flex;
  justify-content: center;
  gap: 10px;
}

.timer-unit {
  font-size: 24px;
  font-weight: 300;
  color: #FFFFFF;
  border: 1px solid rgba(212, 175, 55, 0.4);
  padding: 4px 10px;
  border-radius: 8px;
}

.timer-unit span {
  color: var(--color-gold);
  margin-left: 8px;
}

.club-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.club-card {
  background: #0a0a0a;
  border-radius: 20px;
  padding: 20px;
  border: 1px solid #333333;
}

.club-card-progress {
  margin-bottom: 15px;
}

.claim-text {
  font-size: 10px;
  color: var(--color-gold);
  margin-top: 6px;
  display: block;
}

.club-card-body {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.club-card-info h4 {
  font-size: 16px;
  margin-bottom: 4px;
}

.club-card-info p {
  font-size: 11px;
  color: #999;
}

.club-join-btn {
  background: #1a1a1a;
  border: 1px solid #444;
  color: #E0E0E0;
  padding: 8px 16px;
  border-radius: 20px;
  font-size: 11px;
  font-weight: 600;
}

.more-section-premium {
  padding: 60px 20px 100px;
  display: flex;
  justify-content: center;
}

.gold-outline-btn {
  background: rgba(212, 175, 55, 0.02);
  border: 1px solid rgba(212, 175, 55, 0.3);
  padding: 18px 48px;
  border-radius: 40px;
  color: var(--color-gold);
  display: flex;
  align-items: center;
  gap: 12px;
  font-family: 'Playfair Display', serif;
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 0.15em;
  text-transform: uppercase;
  cursor: pointer;
  transition: all 0.4s cubic-bezier(0.165, 0.84, 0.44, 1);
  box-shadow: 0 4px 15px rgba(0,0,0,0.5);
}

.gold-outline-btn:hover {
  border-color: var(--color-gold);
  background: rgba(212, 175, 55, 0.1);
  box-shadow: 0 0 25px rgba(212, 175, 55, 0.2);
  transform: translateY(-3px);
}

.gold-outline-btn svg {
  transition: transform 0.4s ease;
}

.gold-outline-btn:hover svg {
  transform: translateX(6px);
}
</style>