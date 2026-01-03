<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import api from '../services/api'
import QRCode from 'qrcode'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

interface OrderItem {
  product_id: number
  name: string
  price: number
  quantity: number
}

interface OrderDetail {
  order_id: number
  order_no: string
  status: string
  total_amount: number
  delivery_fee: number
  created_at: string
  delivery_address?: string
  estimated_time?: string
  items: OrderItem[]
  payment_method?: string
}

const order = ref<OrderDetail | null>(null)
const loading = ref(true)
const qrCodeDataUrl = ref('')
const showQRCode = ref(false)

const statusSteps = computed(() => {
  const steps = [
    { status: 'CONFIRMED', label: t('order.status_confirmed') },
    { status: 'PROCESSING', label: t('order.status_processing') },
    { status: 'READY', label: t('order.status_ready') },
    { status: 'COMPLETED', label: t('order.status_completed') }
  ]
  
  if (!order.value) return steps.map(s => ({ ...s, active: false, completed: false }))
  
  const currentIndex = steps.findIndex(s => s.status === order.value?.status)
  return steps.map((step, index) => ({
    ...step,
    active: index === currentIndex,
    completed: index < currentIndex
  }))
})

function formatPrice(price: number): string {
  return price.toFixed(2).replace('.', ',')
}

function formatDate(date: string): string {
  return new Date(date).toLocaleString('de-DE')
}

async function fetchOrder() {
  loading.value = true
  try {
    const response = await api.get(`/api/order/${route.params.id}`)
    if (response.data) {
      order.value = response.data
      generateQRCode()
    }
  } catch (e) {
    console.error('Failed to fetch order:', e)
  } finally {
    loading.value = false
  }
}

async function generateQRCode() {
  if (!order.value) return
  
  // 二维码内容：订单核销URL
  const verifyUrl = `${window.location.origin}/verify/${order.value.order_no}`
  
  try {
    qrCodeDataUrl.value = await QRCode.toDataURL(verifyUrl, {
      width: 200,
      margin: 2,
      color: {
        dark: '#000000',
        light: '#FFFFFF'
      }
    })
  } catch (e) {
    console.error('Failed to generate QR code:', e)
  }
}

function toggleQRCode() {
  showQRCode.value = !showQRCode.value
}

onMounted(() => {
  fetchOrder()
})
</script>

<template>
  <div class="order-detail-page">
    <header class="detail-header">
      <button @click="router.back()" class="back-btn-premium">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
          <polyline points="15 18 9 12 15 6"></polyline>
        </svg>
      </button>
      <h1 class="premium-title">{{ t('order.order_detail') }}</h1>
    </header>

    <div class="detail-container">
      <div v-if="loading" class="loading-container">
        <div class="spinner"></div>
      </div>

      <template v-else-if="order">
        <!-- 二维码核销入口 -->
        <div class="qrcode-section">
          <button @click="toggleQRCode" class="qrcode-btn">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="3" y="3" width="7" height="7"></rect>
              <rect x="14" y="3" width="7" height="7"></rect>
              <rect x="3" y="14" width="7" height="7"></rect>
              <rect x="14" y="14" width="3" height="3"></rect>
              <rect x="18" y="14" width="3" height="3"></rect>
              <rect x="14" y="18" width="3" height="3"></rect>
              <rect x="18" y="18" width="3" height="3"></rect>
            </svg>
            <span>{{ t('order.show_qrcode') }}</span>
          </button>
          
          <div v-if="showQRCode" class="qrcode-modal" @click="showQRCode = false">
            <div class="qrcode-content" @click.stop>
              <button class="qrcode-close" @click="showQRCode = false">&times;</button>
              <h3>{{ t('order.qrcode_title') }}</h3>
              <p class="order-no">{{ order.order_no }}</p>
              <img v-if="qrCodeDataUrl" :src="qrCodeDataUrl" alt="Order QR Code" class="qrcode-image" />
              <p class="qrcode-tip">{{ t('order.qrcode_tip') }}</p>
            </div>
          </div>
        </div>

        <!-- 状态指示 -->
        <div class="status-box-premium">
          <div class="stepper-horizontal">
            <div v-for="(step, index) in statusSteps" :key="step.status" class="step-unit" :class="{ active: step.active, completed: step.completed }">
              <div class="dot-wrapper">
                <div class="p-dot">
                  <svg v-if="step.completed" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3">
                    <path d="M20 6L9 17l-5-5"/>
                  </svg>
                </div>
              </div>
              <span class="label">{{ step.label }}</span>
            </div>
            <div class="progress-bg-line"></div>
          </div>
        </div>

        <!-- 订单核心信息 -->
        <div class="info-card-premium">
          <div class="card-top">
            <div class="id-group">
              <span class="tag">{{ t('order.order_no') }}</span>
              <span class="val">#{{ order.order_no }}</span>
            </div>
            <span class="date">{{ formatDate(order.created_at) }}</span>
          </div>

          <div class="info-grid">
            <div class="info-item">
              <label>{{ t('order.status') }}</label>
              <p :class="['status-badge', order.status.toLowerCase()]">{{ t(`order.status_${order.status.toLowerCase()}`) }}</p>
            </div>
            <div class="info-item">
              <label>{{ t('order.payment_method') }}</label>
              <p>{{ order.payment_method || 'Barzahlung' }}</p>
            </div>
            <div v-if="order.delivery_address" class="info-item full-width">
              <label>{{ t('checkout.address') }}</label>
              <p>{{ order.delivery_address }}</p>
            </div>
            <div v-if="order.estimated_time" class="info-item">
              <label>{{ t('checkout.delivery_time') }}</label>
              <p class="gold-highlight">{{ order.estimated_time }}</p>
            </div>
          </div>
        </div>

        <!-- 商品清单 -->
        <div class="items-card-premium">
          <h3 class="box-title">{{ t('cart.summary') }}</h3>
          
          <div class="items-list">
            <div v-for="(item, index) in order.items" :key="index" class="item-entry">
              <div class="entry-main">
                <span class="qty">x{{ item.quantity }}</span>
                <span class="name">{{ item.name }}</span>
              </div>
              <span class="price">€{{ formatPrice(item.price * item.quantity) }}</span>
            </div>
          </div>

          <div class="summary-details">
            <div class="s-row">
              <span>{{ t('common.subtotal') }}</span>
              <span>€{{ formatPrice(order.total_amount - order.delivery_fee) }}</span>
            </div>
            <div class="s-row">
              <span>{{ t('common.delivery') }}</span>
              <span class="gold">€{{ formatPrice(order.delivery_fee) }}</span>
            </div>
            <div class="divider"></div>
            <div class="s-row total">
              <span>{{ t('common.total') }}</span>
              <span class="gold-val">€{{ formatPrice(order.total_amount) }}</span>
            </div>
          </div>
        </div>
      </template>

      <div v-else class="empty-state">
        <p>{{ t('common.no_results') }}</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.order-detail-page {
  background-color: #050505;
  min-height: 100vh;
  padding: 40px 20px 100px;
  color: #fff;
  font-family: 'Inter', sans-serif;
}

.loading-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 300px;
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

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: #666;
}

.detail-header {
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 24px;
  position: relative;
}

.back-btn-premium {
  position: absolute;
  left: 0;
  background: none;
  border: 1px solid #222;
  width: 44px;
  height: 44px;
  border-radius: 50%;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.premium-title {
  font-family: 'Playfair Display', serif;
  font-size: 24px;
  color: var(--color-gold);
  margin: 0;
}

.detail-container {
  max-width: 600px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* ========== 二维码入口 ========== */
.qrcode-section {
  text-align: center;
}

.qrcode-btn {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 14px 28px;
  background: linear-gradient(135deg, #1a1a1a 0%, #0a0a0a 100%);
  border: 1px solid #333;
  border-radius: 12px;
  color: var(--color-gold);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
}

.qrcode-btn:hover {
  border-color: var(--color-gold);
  box-shadow: 0 0 20px rgba(212, 175, 55, 0.2);
}

.qrcode-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.85);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: 20px;
}

.qrcode-content {
  background: #0a0a0a;
  border: 1px solid #333;
  border-radius: 20px;
  padding: 30px;
  text-align: center;
  max-width: 320px;
  width: 100%;
  position: relative;
}

.qrcode-close {
  position: absolute;
  top: 12px;
  right: 12px;
  background: none;
  border: none;
  color: #666;
  font-size: 24px;
  cursor: pointer;
}

.qrcode-close:hover {
  color: #fff;
}

.qrcode-content h3 {
  color: var(--color-gold);
  font-family: 'Playfair Display', serif;
  margin: 0 0 8px;
  font-size: 18px;
}

.qrcode-content .order-no {
  color: #888;
  font-size: 12px;
  margin: 0 0 20px;
}

.qrcode-image {
  width: 180px;
  height: 180px;
  margin-bottom: 16px;
  border-radius: 8px;
  background: #fff;
  padding: 8px;
}

.qrcode-tip {
  color: #666;
  font-size: 12px;
  margin: 0;
}

/* ========== 状态指示 ========== */
.status-box-premium {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 20px;
  padding: 24px 16px;
}

.stepper-horizontal {
  display: flex;
  justify-content: space-between;
  position: relative;
}

.step-unit {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  z-index: 2;
  flex: 1;
}

.dot-wrapper {
  width: 24px;
  height: 24px;
  background: #0a0a0a;
  display: flex;
  align-items: center;
  justify-content: center;
}

.p-dot {
  width: 10px;
  height: 10px;
  background: #222;
  border-radius: 50%;
  transition: all 0.4s ease;
  display: flex;
  align-items: center;
  justify-content: center;
}

.step-unit.active .p-dot {
  background: var(--color-gold);
  box-shadow: 0 0 15px var(--color-gold);
}

.step-unit.completed .p-dot {
  width: 20px;
  height: 20px;
  background: var(--gradient-gold);
  color: #000;
}

.step-unit .label {
  font-size: 10px;
  color: #444;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  text-align: center;
}

.step-unit.active .label { color: var(--color-gold); font-weight: 700; }

.progress-bg-line {
  position: absolute;
  top: 11px;
  left: 10%;
  right: 10%;
  height: 1px;
  background: #1a1a1a;
  z-index: 1;
}

/* ========== 信息卡片 ========== */
.info-card-premium {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 20px;
  padding: 20px;
}

.card-top {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 20px;
}

.id-group { display: flex; flex-direction: column; gap: 4px; }
.id-group .tag { font-size: 10px; color: #666; text-transform: uppercase; }
.id-group .val { font-family: 'Playfair Display', serif; font-size: 18px; color: #fff; }
.date { font-size: 12px; color: #888; }

.info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.info-item.full-width {
  grid-column: 1 / -1;
}

.info-item label {
  font-size: 10px;
  color: #666;
  text-transform: uppercase;
}

.info-item p { 
  font-size: 13px; 
  color: #ccc; 
  line-height: 1.4; 
  margin: 0;
}

.gold-highlight { color: var(--color-gold) !important; font-weight: 700; }

.status-badge {
  display: inline-block;
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 600;
  text-transform: uppercase;
}

.status-badge.confirmed { background: #e3f2fd; color: #1976d2; }
.status-badge.processing { background: #fff3e0; color: #f57c00; }
.status-badge.ready { background: #e8f5e9; color: #388e3c; }
.status-badge.completed { background: #e8f5e9; color: #2e7d32; }
.status-badge.cancelled { background: #ffebee; color: #d32f2f; }
.status-badge.pending { background: #fff3e0; color: #f57c00; }

/* ========== 商品清单 ========== */
.items-card-premium {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 20px;
  padding: 20px;
}

.box-title {
  font-size: 12px;
  color: #666;
  text-transform: uppercase;
  margin-bottom: 16px;
  letter-spacing: 0.1em;
}

.items-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.item-entry {
  display: flex;
  justify-content: space-between;
  font-size: 14px;
}

.entry-main { display: flex; gap: 12px; }
.entry-main .qty { color: var(--color-gold); font-weight: 700; }
.entry-main .name { color: #ccc; }
.item-entry .price { font-weight: 600; color: #fff; }

.summary-details {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid rgba(255, 255, 255, 0.05);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.s-row { display: flex; justify-content: space-between; font-size: 13px; color: #888; }
.s-row .gold { color: var(--color-gold); }
.divider { height: 1px; background: rgba(255, 255, 255, 0.05); margin: 4px 0; }
.total { color: #fff; margin-top: 4px; font-size: 14px; }
.gold-val { font-size: 20px; color: var(--color-gold); font-weight: 300; }
</style>
