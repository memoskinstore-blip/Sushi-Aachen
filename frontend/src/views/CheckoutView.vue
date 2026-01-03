<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useCartStore } from '../stores/cart'

const { t } = useI18n()
const router = useRouter()
const cartStore = useCartStore()

const step = ref(1)
const loading = ref(false)

const contactName = ref('')
const contactPhone = ref('')
const contactEmail = ref('')
const address = ref('')
const postalCode = ref('')
const city = ref('')
const deliveryTime = ref('asap')
const paymentMethod = ref('cash')
const note = ref('')

const cartItems = computed(() => cartStore.items)
const subtotal = computed(() => cartStore.subtotal)
const deliveryFee = computed(() => cartStore.deliveryFee)
const total = computed(() => cartStore.total)

function nextStep() {
  if (step.value < 3) {
    step.value++
  }
}

function prevStep() {
  if (step.value > 1) {
    step.value--
  }
}

async function submitOrder() {
  loading.value = true
  
  try {
    // Simulate order creation
    await new Promise(resolve => setTimeout(resolve, 1500))
    
    cartStore.clear()
    router.push('/order-success')
  } catch (error) {
    console.error('Order failed:', error)
  } finally {
    loading.value = false
  }
}

function getPaymentMethodName(method: string): string {
  const names: Record<string, string> = {
    cash: t('checkout.cash'),
    paypal: 'PayPal',
    wechat: t('payment.wechat'),
    alipay: t('payment.alipay'),
    card: t('checkout.card')
  }
  return names[method] || method
}
</script>

<template>
  <div class="checkout-page">
    <!-- 进度步骤 -->
    <div class="checkout-stepper">
      <div class="stepper-item" :class="{ active: step >= 1, completed: step > 1 }">
        <div class="step-dot">1</div>
        <span class="step-text">{{ t('checkout.delivery') }}</span>
      </div>
      <div class="step-line" :class="{ active: step > 1 }"></div>
      <div class="stepper-item" :class="{ active: step >= 2, completed: step > 2 }">
        <div class="step-dot">2</div>
        <span class="step-text">{{ t('checkout.payment') }}</span>
      </div>
      <div class="step-line" :class="{ active: step > 2 }"></div>
      <div class="stepper-item" :class="{ active: step >= 3 }">
        <div class="step-dot">3</div>
        <span class="step-text">{{ t('checkout.confirm') }}</span>
      </div>
    </div>

    <div class="checkout-layout">
      <!-- 主表单区 -->
      <div class="main-form">
        <!-- Step 1: 配送信息 -->
        <div v-if="step === 1" class="form-card">
          <h2 class="form-title">{{ t('checkout.delivery_info') }}</h2>
          
          <div class="input-grid">
            <div class="input-group">
              <label>{{ t('auth.name') }} *</label>
              <input v-model="contactName" type="text" class="premium-input" />
            </div>
            <div class="input-group">
              <label>{{ t('auth.phone') }} *</label>
              <input v-model="contactPhone" type="tel" class="premium-input" />
            </div>
          </div>
          
          <div class="input-group">
            <label>{{ t('auth.email') }}</label>
            <input v-model="contactEmail" type="email" class="premium-input" />
          </div>
          
          <div class="input-group">
            <label>{{ t('checkout.address') }} *</label>
            <input v-model="address" type="text" class="premium-input" />
          </div>
          
          <div class="input-grid">
            <div class="input-group">
              <label>{{ t('checkout.postal') }}</label>
              <input v-model="postalCode" type="text" class="premium-input" />
            </div>
            <div class="input-group">
              <label>{{ t('checkout.city') }}</label>
              <input v-model="city" type="text" class="premium-input" />
            </div>
          </div>

          <div class="action-footer">
            <button class="gold-btn lg" @click="nextStep">
              {{ t('common.next') }}
            </button>
          </div>
        </div>

        <!-- Step 2: 支付方式 -->
        <div v-if="step === 2" class="form-card">
          <h2 class="form-title">{{ t('checkout.payment_method') }}</h2>
          
          <div class="payment-grid">
            <div 
              class="pay-card" 
              :class="{ active: paymentMethod === 'cash' }"
              @click="paymentMethod = 'cash'"
            >
              <span class="icon">💵</span>
              <span class="name">{{ t('checkout.cash') }}</span>
              <div class="check-mark"></div>
            </div>
            
            <div 
              class="pay-card" 
              :class="{ active: paymentMethod === 'paypal' }"
              @click="paymentMethod = 'paypal'"
            >
              <span class="icon">🔵</span>
              <span class="name">PayPal</span>
              <div class="check-mark"></div>
            </div>
            
            <div 
              class="pay-card" 
              :class="{ active: paymentMethod === 'wechat' }"
              @click="paymentMethod = 'wechat'"
            >
              <span class="icon">💚</span>
              <span class="name">{{ t('payment.wechat') }}</span>
              <div class="check-mark"></div>
            </div>
            
            <div 
              class="pay-card" 
              :class="{ active: paymentMethod === 'alipay' }"
              @click="paymentMethod = 'alipay'"
            >
              <span class="icon">💙</span>
              <span class="name">{{ t('payment.alipay') }}</span>
              <div class="check-mark"></div>
            </div>
          </div>

          <div class="input-group mt-32">
            <label>{{ t('checkout.note') }}</label>
            <textarea v-model="note" class="premium-input" rows="3"></textarea>
          </div>

          <div class="action-footer split">
            <button class="outline-btn" @click="prevStep">{{ t('common.prev') }}</button>
            <button class="gold-btn lg" @click="nextStep">{{ t('common.next') }}</button>
          </div>
        </div>

        <!-- Step 3: 最终确认 -->
        <div v-if="step === 3" class="form-card">
          <h2 class="form-title">{{ t('checkout.order_confirm') }}</h2>
          
          <div class="review-section">
            <div class="review-item">
              <h6>{{ t('checkout.delivery_to') }}</h6>
              <p>{{ contactName }}</p>
              <p>{{ address }}, {{ postalCode }} {{ city }}</p>
              <p class="phone">{{ contactPhone }}</p>
            </div>
            
            <div class="review-item">
              <h6>{{ t('checkout.payment') }}</h6>
              <p>{{ getPaymentMethodName(paymentMethod) }}</p>
            </div>
          </div>

          <div class="action-footer split">
            <button class="outline-btn" @click="prevStep">{{ t('common.prev') }}</button>
            <button class="gold-btn lg" @click="submitOrder" :disabled="loading">
              <span v-if="loading" class="spinner"></span>
              <span v-else>{{ t('checkout.place_order') }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- 侧边摘要 (Desktop only) -->
      <aside class="order-summary-aside">
        <div class="summary-box">
          <h3 class="box-title">{{ t('cart.summary') }}</h3>
          
          <div class="item-list">
            <div v-for="item in cartItems" :key="item.productId" class="mini-item">
              <span class="q">x{{ item.quantity }}</span>
              <span class="n">{{ item.name }}</span>
              <span class="p">€{{ (item.price * item.quantity).toFixed(2) }}</span>
            </div>
          </div>
          
          <div class="summary-calc">
            <div class="calc-row">
              <span>{{ t('common.subtotal') }}</span>
              <span>€{{ subtotal.toFixed(2) }}</span>
            </div>
            <div class="calc-row free">
              <span>{{ t('common.delivery') }}</span>
              <span>{{ deliveryFee === 0 ? t('common.free') : `€${deliveryFee.toFixed(2)}` }}</span>
            </div>
            <div class="divider"></div>
            <div class="calc-row total">
              <span>{{ t('common.total') }}</span>
              <span class="gold-text">€{{ total.toFixed(2) }}</span>
            </div>
          </div>
        </div>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.checkout-page {
  background-color: #050505;
  min-height: 100vh;
  padding: 40px 20px 100px;
  color: #fff;
  font-family: 'Inter', sans-serif;
}

/* ========== 步骤条 ========== */
.checkout-stepper {
  display: flex;
  align-items: center;
  justify-content: center;
  max-width: 600px;
  margin: 0 auto 50px;
}

.stepper-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  position: relative;
  z-index: 2;
}

.step-dot {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: #1a1a1a;
  border: 1px solid #333;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 700;
  color: #666;
  transition: all 0.4s ease;
}

.step-text {
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: #444;
}

.stepper-item.active .step-dot {
  border-color: var(--color-gold);
  color: var(--color-gold);
  box-shadow: 0 0 15px rgba(212, 175, 55, 0.2);
}

.stepper-item.completed .step-dot {
  background: var(--gradient-gold);
  border: none;
  color: #000;
}

.step-line {
  flex: 1;
  height: 1px;
  background: #1a1a1a;
  margin: 0 -10px 22px;
  position: relative;
  top: -8px;
}

.step-line.active {
  background: var(--color-gold);
}

/* ========== 布局 ========== */
.checkout-layout {
  display: flex;
  flex-direction: column;
  gap: 40px;
  max-width: 1100px;
  margin: 0 auto;
}

@media (min-width: 992px) {
  .checkout-layout { flex-direction: row; }
  .main-form { flex: 1; }
  .order-summary-aside { width: 380px; }
}

.form-card {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 24px;
  padding: 32px;
}

.form-title {
  font-family: 'Playfair Display', serif;
  font-size: 24px;
  color: var(--color-gold);
  margin-bottom: 32px;
}

/* ========== 输入框 ========== */
.input-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-bottom: 20px;
}

@media (max-width: 576px) {
  .input-grid { grid-template-columns: 1fr; }
}

.input-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 20px;
}

.input-group label {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: #666;
}

.premium-input {
  background: #050505;
  border: 1px solid #222;
  border-radius: 12px;
  padding: 14px 16px;
  color: #fff;
  font-size: 14px;
  transition: all 0.3s ease;
}

.premium-input:focus {
  outline: none;
  border-color: var(--color-gold);
  box-shadow: 0 0 10px rgba(212, 175, 55, 0.1);
}

/* ========== 支付方式 ========== */
.payment-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.pay-card {
  background: #111;
  border: 1px solid #222;
  border-radius: 16px;
  padding: 24px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  transition: all 0.3s ease;
  position: relative;
}

.pay-card .icon { font-size: 24px; }
.pay-card .name { font-size: 13px; font-weight: 600; }

.pay-card.active {
  border-color: var(--color-gold);
  background: rgba(212, 175, 55, 0.05);
}

.pay-card.active .check-mark {
  position: absolute;
  top: 12px;
  right: 12px;
  width: 10px;
  height: 10px;
  background: var(--color-gold);
  border-radius: 50%;
  box-shadow: 0 0 8px var(--color-gold);
}

/* ========== 确认页 ========== */
.review-section {
  display: flex;
  flex-direction: column;
  gap: 32px;
}

.review-item h6 {
  color: var(--color-gold);
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.15em;
  margin-bottom: 12px;
}

.review-item p {
  color: #aaa;
  font-size: 14px;
  margin-bottom: 4px;
}

.review-item .phone { color: #fff; margin-top: 8px; }

/* ========== 按钮 ========== */
.action-footer {
  margin-top: 40px;
  display: flex;
}

.action-footer.split {
  justify-content: space-between;
  gap: 16px;
}

.gold-btn {
  background: var(--gradient-gold);
  border: none;
  border-radius: 30px;
  color: #000;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  cursor: pointer;
  transition: all 0.3s ease;
}

.gold-btn.lg {
  padding: 16px 48px;
  font-size: 14px;
}

.outline-btn {
  background: transparent;
  border: 1px solid #333;
  color: #666;
  border-radius: 30px;
  padding: 16px 32px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
}

.gold-btn:hover { transform: translateY(-2px); box-shadow: 0 5px 20px rgba(212, 175, 55, 0.3); }

/* ========== 侧边栏摘要 ========== */
.summary-box {
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 24px;
  padding: 24px;
}

.box-title { font-size: 16px; margin-bottom: 24px; letter-spacing: 0.1em; }

.mini-item {
  display: flex;
  gap: 12px;
  font-size: 13px;
  margin-bottom: 12px;
}

.mini-item .q { color: var(--color-gold); font-weight: 700; }
.mini-item .n { flex: 1; color: #888; }
.mini-item .p { font-weight: 600; }

.summary-calc {
  margin-top: 24px;
}

.calc-row {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  margin-bottom: 8px;
  color: #666;
}

.calc-row.free span:last-child { color: var(--color-gold); }

.divider { height: 1px; background: rgba(255, 255, 255, 0.05); margin: 16px 0; }

.calc-row.total { font-size: 20px; color: #fff; margin-top: 10px; }
.gold-text { color: var(--color-gold); font-weight: 300; }

.mt-32 { margin-top: 32px; }
</style>