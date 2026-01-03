<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import { useCartStore } from '../stores/cart'
import api from '../services/api'

const { t, locale } = useI18n()
const router = useRouter()
const route = useRoute()
const cartStore = useCartStore()

const paymentMethod = ref('cash')
const loading = ref(false)
const orderInfo = ref<any>(null)
const showQRCode = ref(false)
const qrCodeUrl = ref('')
const availableMethods = ref<any[]>([])
const methodsLoading = ref(true)

// 图标映射
const iconMap: Record<string, string> = {
  paypal: '🔵',
  cash: '💵',
  wechat: '💚',
  alipay: '💙',
  'credit-card': '💳',
  bank: '🏦'
}

// 获取本地化名称
function getMethodName(method: any) {
  if (method.name) {
    const lang = locale.value as keyof typeof method.name
    return method.name[lang] || method.name.de || method.name.en || method.payment_type
  }
  return method.payment_type
}

// 支付方式列表（从API获取）
const paymentMethods = computed(() => {
  if (methodsLoading.value) {
    // 加载中时返回默认列表
    return [
      { id: 'cash', name: t('checkout.cash'), icon: '💵', desc: t('payment.cash_desc') },
      { id: 'paypal', name: 'PayPal', icon: '🔵', desc: t('payment.paypal_desc') }
    ]
  }
  
  if (availableMethods.value.length === 0) {
    return []
  }
  
  return availableMethods.value.map(m => ({
    id: m.payment_type,
    name: getMethodName(m),
    icon: iconMap[m.icon] || iconMap[m.payment_type] || '💳',
    desc: m.description ? (m.description[locale.value] || m.description.de || m.description.en) : t('payment.cash_desc')
  }))
})

const total = computed(() => cartStore.total)

// 获取可用的支付方式
async function fetchPaymentMethods() {
  methodsLoading.value = true
  try {
    const response = await api.get('/api/payment/methods')
    if (response.data && response.data.payment_methods) {
      availableMethods.value = response.data.payment_methods
      // 设置默认选中第一个
      if (availableMethods.value.length > 0) {
        paymentMethod.value = availableMethods.value[0].payment_type
      }
    }
  } catch (e) {
    console.error('Failed to fetch payment methods:', e)
    // 使用默认支付方式
    availableMethods.value = []
  } finally {
    methodsLoading.value = false
  }
}

onMounted(async () => {
  await fetchPaymentMethods()
  
  // 如果有订单信息则显示
  const orderData = route.query.orderData
  if (orderData) {
    try {
      orderInfo.value = JSON.parse(orderData as string)
    } catch (e) {
      console.error('Failed to parse order data')
    }
  }
})

async function processPayment() {
  loading.value = true
  
  try {
    switch (paymentMethod.value) {
      case 'cash':
        await handleCashPayment()
        break
      case 'paypal':
        await handlePayPalPayment()
        break
      case 'wechat':
        await handleWeChatPayment()
        break
      case 'alipay':
        await handleAlipayPayment()
        break
      default:
        await handleCashPayment()
    }
  } catch (error) {
    console.error('Payment failed:', error)
    alert(t('payment.error'))
  } finally {
    loading.value = false
  }
}

async function handleCashPayment() {
  await new Promise(resolve => setTimeout(resolve, 1000))
  cartStore.clear()
  router.push({
    path: '/order-success',
    query: { 
      orderNo: `ORD${Date.now()}`,
      paymentMethod: 'cash',
      amount: total.value.toFixed(2)
    }
  })
}

async function handlePayPalPayment() {
  const orderNo = `ORD${Date.now()}`
  alert(t('payment.paypal_redirect'))
  await new Promise(resolve => setTimeout(resolve, 1500))
  cartStore.clear()
  router.push({
    path: '/order-success',
    query: { 
      orderNo,
      paymentMethod: 'paypal',
      amount: total.value.toFixed(2)
    }
  })
}

async function handleWeChatPayment() {
  const orderNo = `ORD${Date.now()}`
  const amount = total.value.toFixed(2)
  qrCodeUrl.value = `https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=weixin://wxpay/bizpayurl?pr=${orderNo}`
  showQRCode.value = true
  alert(t('payment.wechat_qr_alert'))
  await new Promise(resolve => setTimeout(resolve, 3000))
  showQRCode.value = false
  cartStore.clear()
  router.push({
    path: '/order-success',
    query: { 
      orderNo,
      paymentMethod: 'wechat',
      amount
    }
  })
}

async function handleAlipayPayment() {
  const orderNo = `ORD${Date.now()}`
  const amount = total.value.toFixed(2)
  qrCodeUrl.value = `https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=alipayqr://platformapi/startapp?saId=10000007&qrcode=${orderNo}`
  showQRCode.value = true
  alert(t('payment.alipay_qr_alert'))
  await new Promise(resolve => setTimeout(resolve, 3000))
  showQRCode.value = false
  cartStore.clear()
  router.push({
    path: '/order-success',
    query: { 
      orderNo,
      paymentMethod: 'alipay',
      amount
    }
  })
}

function closeQRCode() {
  showQRCode.value = false
}
</script>

<template>
  <div class="payment-page">
    <header class="page-header text-center">
      <h1 class="premium-title">{{ t('checkout.payment') }}</h1>
    </header>

    <div class="payment-container">
              <!-- 支付方式卡片 -->
              <div class="payment-box">
                <h3 class="section-title">{{ t('checkout.payment_method') }}</h3>
                
                <div v-if="methodsLoading" class="loading-state">
                  <div class="spinner"></div>
                  <p>{{ t('common.loading') }}</p>
                </div>
                
                <div v-else-if="paymentMethods.length === 0" class="empty-state">
                  <p>⚠️ {{ t('common.error') }}</p>
                  <p class="empty-desc">{{ t('admin.no_payment_methods') }}</p>
                </div>
                
                <div v-else class="payment-options">
                  <div 
                    v-for="method in paymentMethods" 
                    :key="method.id"
                    class="pay-option-card" 
                    :class="{ active: paymentMethod === method.id }"
                    @click="paymentMethod = method.id"
                  >
                    <div class="option-header">
                      <span class="icon">{{ method.icon }}</span>
                      <span class="name">{{ method.name }}</span>
                      <div class="radio-indicator"></div>
                    </div>
                    
                    <p class="method-desc">{{ method.desc }}</p>
                  </div>
                </div>
              </div>
      <!-- 费用摘要 -->
      <div class="fee-summary-box">
        <h3 class="section-title">{{ t('cart.summary') }}</h3>
        
        <div class="fee-rows">
          <div class="fee-row">
            <span class="label">{{ t('common.subtotal') }}</span>
            <span class="val">€{{ cartStore.subtotal.toFixed(2) }}</span>
          </div>
          
          <div class="fee-row">
            <span class="label">{{ t('common.delivery') }}</span>
            <span class="val gold">{{ cartStore.deliveryFee === 0 ? t('common.free') : `€${cartStore.deliveryFee.toFixed(2)}` }}</span>
          </div>
          
          <div class="divider"></div>
          
          <div class="fee-row total">
            <span class="label">{{ t('common.total') }}</span>
            <span class="val total-price">€{{ total.toFixed(2) }}</span>
          </div>
        </div>
      </div>

      <!-- 提交按钮 -->
      <div class="payment-actions">
        <button 
          class="pay-now-btn" 
          @click="processPayment" 
          :disabled="loading || methodsLoading || paymentMethods.length === 0"
        >
          <span v-if="loading" class="spinner"></span>
          <span v-else-if="methodsLoading">{{ t('common.loading') }}</span>
          <span v-else-if="paymentMethods.length === 0">{{ t('common.error') }}</span>
          <span v-else>{{ t('checkout.place_order') }}</span>
        </button>
      </div>

      <!-- 支付说明 -->
      <div class="payment-notice">
        <p v-if="paymentMethod === 'cash'">{{ t('payment.cash_notice') }}</p>
        <p v-else-if="paymentMethod === 'paypal'">{{ t('payment.paypal_notice') }}</p>
        <p v-else-if="paymentMethod === 'wechat'">{{ t('payment.wechat_notice') }}</p>
        <p v-else-if="paymentMethod === 'alipay'">{{ t('payment.alipay_notice') }}</p>
      </div>
    </div>

    <!-- 二维码弹窗 -->
    <div v-if="showQRCode" class="qr-overlay" @click="closeQRCode">
      <div class="qr-popup" @click.stop>
        <h3 class="qr-title">{{ paymentMethod === 'wechat' ? t('payment.wechat_scan') : t('payment.alipay_scan') }}</h3>
        <img :src="qrCodeUrl" alt="QR Code" class="qr-image" />
        <p class="qr-tip">{{ t('payment.scan_tip') }}</p>
        <button class="close-btn" @click="closeQRCode">{{ t('common.close') }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.payment-page {
  background-color: #050505;
  min-height: 100vh;
  padding: 40px 20px 100px;
  color: #fff;
  font-family: 'Inter', sans-serif;
}

.premium-title {
  font-family: 'Playfair Display', serif;
  font-size: 28px;
  color: var(--color-gold);
  margin-bottom: 40px;
}

.payment-container {
  max-width: 500px;
  margin: 0 auto;
}

.section-title {
  font-size: 14px;
  color: #666;
  text-transform: uppercase;
  letter-spacing: 0.15em;
  margin-bottom: 20px;
}

/* ========== 支付选项 ========== */
.payment-options {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-bottom: 32px;
}

.pay-option-card {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 20px;
  padding: 20px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.pay-option-card.active {
  border-color: var(--color-gold);
  background: rgba(212, 175, 55, 0.05);
  box-shadow: 0 0 20px rgba(212, 175, 55, 0.05);
}

.option-header {
  display: flex;
  align-items: center;
  gap: 16px;
  position: relative;
}

.option-header .icon { font-size: 24px; }
.option-header .name { font-size: 16px; font-weight: 600; flex: 1; }

.radio-indicator {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  border: 1px solid #333;
  position: relative;
}

.pay-option-card.active .radio-indicator {
  border-color: var(--color-gold);
}

.pay-option-card.active .radio-indicator::after {
  content: '';
  position: absolute;
  top: 3px;
  left: 3px;
  width: 10px;
  height: 10px;
  background: var(--gradient-gold);
  border-radius: 50%;
}

.method-desc {
  margin-top: 12px;
  font-size: 12px;
  color: #666;
  padding-left: 40px;
}

/* ========== Loading & Empty States ========== */
.loading-state, .empty-state {
  text-align: center;
  padding: 40px 20px;
  color: #666;
}

.loading-state .spinner {
  width: 32px;
  height: 32px;
  border: 2px solid rgba(212, 175, 55, 0.2);
  border-top-color: var(--color-gold);
  margin: 0 auto 16px;
}

.empty-state {
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 16px;
}

.empty-state p {
  font-size: 16px;
  color: #ff6b35;
}

.empty-desc {
  font-size: 14px !important;
  color: #888 !important;
  margin-top: 8px !important;
}

/* ========== 费用摘要 ========== */
.fee-summary-box {
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 24px;
  padding: 24px;
  margin-bottom: 40px;
}

.fee-rows {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.fee-row {
  display: flex;
  justify-content: space-between;
  font-size: 14px;
}

.fee-row .label { color: #666; }
.fee-row .val.gold { color: var(--color-gold); }

.divider { height: 1px; background: rgba(255, 255, 255, 0.05); margin: 8px 0; }

.fee-row.total { margin-top: 8px; }
.total-price { font-size: 24px; color: var(--color-gold); font-weight: 300; }

/* ========== 支付按钮 ========== */
.pay-now-btn {
  width: 100%;
  background: var(--gradient-gold);
  border: none;
  border-radius: 30px;
  padding: 18px;
  color: #000;
  font-weight: 800;
  font-size: 14px;
  letter-spacing: 0.15em;
  text-transform: uppercase;
  cursor: pointer;
  transition: all 0.3s ease;
}

.pay-now-btn:active { transform: scale(0.98); }
.pay-now-btn:disabled { opacity: 0.6; cursor: not-allowed; }

/* ========== 支付说明 ========== */
.payment-notice {
  margin-top: 24px;
  padding: 16px;
  background: rgba(212, 175, 55, 0.1);
  border: 1px solid rgba(212, 175, 55, 0.2);
  border-radius: 12px;
}

.payment-notice p {
  font-size: 13px;
  color: #d4af37;
  line-height: 1.6;
}

/* ========== 二维码弹窗 ========== */
.qr-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.8);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.qr-popup {
  background: #1a1a1a;
  border-radius: 24px;
  padding: 32px;
  text-align: center;
  max-width: 320px;
}

.qr-title {
  font-size: 18px;
  color: var(--color-gold);
  margin-bottom: 20px;
}

.qr-image {
  width: 200px;
  height: 200px;
  margin-bottom: 16px;
}

.qr-tip {
  font-size: 13px;
  color: #888;
  margin-bottom: 20px;
}

.close-btn {
  background: transparent;
  border: 1px solid #444;
  color: #888;
  padding: 12px 32px;
  border-radius: 24px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.close-btn:hover {
  border-color: var(--color-gold);
  color: var(--color-gold);
}

/* ========== Loading ========== */
.spinner {
  display: inline-block;
  width: 20px;
  height: 20px;
  border: 2px solid rgba(0, 0, 0, 0.1);
  border-radius: 50%;
  border-top-color: #000;
  animation: spin 1s ease-in-out infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
