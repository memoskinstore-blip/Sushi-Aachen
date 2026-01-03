<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useCartStore } from '../stores/cart'

const { t } = useI18n()
const router = useRouter()
const cartStore = useCartStore()

const cartItems = computed(() => cartStore.items)
const subtotal = computed(() => cartStore.subtotal)
const deliveryFee = computed(() => cartStore.deliveryFee)
const total = computed(() => cartStore.total)

function updateQuantity(productId: number, delta: number) {
  const item = cartItems.value.find(i => i.productId === productId)
  if (item) {
    const newQty = item.quantity + delta
    if (newQty > 0) {
      cartStore.updateQuantity(productId, newQty)
    } else {
      cartStore.removeItem(productId)
    }
  }
}

function removeItem(productId: number) {
  cartStore.removeItem(productId)
}

function proceedToCheckout() {
  router.push('/checkout')
}
</script>

<template>
  <div class="cart-page">
    <header class="page-header text-center">
      <h1 class="premium-title">{{ t('nav.cart') }}</h1>
      <p class="item-count" v-if="cartItems.length > 0">{{ cartItems.length }} {{ t('common.items') }}</p>
    </header>

    <!-- Empty Cart -->
    <div v-if="cartItems.length === 0" class="empty-cart text-center">
      <div class="empty-icon-wrapper">
        <svg width="60" height="60" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
          <circle cx="9" cy="21" r="1"></circle>
          <circle cx="20" cy="21" r="1"></circle>
          <path d="M1 1h4l2.68 13.39a2 2 0 0 0 2 1.61h9.72a2 2 0 0 0 2-1.61L23 6H6"></path>
        </svg>
      </div>
      <h2>{{ t('cart.empty_title') }}</h2>
      <p class="empty-desc">{{ t('cart.empty_desc') }}</p>
      <button class="go-shop-btn" @click="router.push('/menu')">
        {{ t('nav.menu') }}
      </button>
    </div>

    <!-- Cart Items -->
    <div v-else class="cart-container">
      <div class="cart-list">
        <div v-for="item in cartItems" :key="item.productId" class="cart-item-card">
          <div class="item-img-box">
            <img :src="item.imageUrl" :alt="item.name" class="img-cover" />
          </div>
          
          <div class="item-main">
            <div class="item-info">
              <h3 class="item-name">{{ item.name }}</h3>
              <p class="item-price">€{{ item.price.toFixed(2) }}</p>
            </div>
            
            <div class="item-actions">
              <div class="qty-control">
                <button class="qty-btn" @click="updateQuantity(item.productId, -1)">−</button>
                <span class="qty-num">{{ item.quantity }}</span>
                <button class="qty-btn" @click="updateQuantity(item.productId, 1)">+</button>
              </div>
              
              <div class="item-subtotal">
                €{{ (item.price * item.quantity).toFixed(2) }}
              </div>
              
              <button class="remove-btn" @click="removeItem(item.productId)">
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M3 6h18M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Summary -->
      <div class="cart-summary-card">
        <h3 class="summary-title">{{ t('cart.summary') }}</h3>
        
        <div class="summary-details">
          <div class="summary-row">
            <span class="label">{{ t('common.subtotal') }}</span>
            <span class="val">€{{ subtotal.toFixed(2) }}</span>
          </div>
          
          <div class="summary-row">
            <span class="label">{{ t('common.delivery') }}</span>
            <span class="val fee" :class="{ free: deliveryFee === 0 }">
              {{ deliveryFee === 0 ? t('common.free') : `€${deliveryFee.toFixed(2)}` }}
            </span>
          </div>
          
          <div class="divider"></div>
          
          <div class="summary-row total">
            <span class="label">{{ t('common.total') }}</span>
            <span class="val total-price">€{{ total.toFixed(2) }}</span>
          </div>
        </div>

        <button class="checkout-btn" @click="proceedToCheckout">
          {{ t('cart.checkout') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cart-page {
  background-color: #050505;
  min-height: 100vh;
  padding: 40px 20px 120px;
  color: #fff;
  font-family: 'Inter', sans-serif;
}

.premium-title {
  font-family: 'Playfair Display', serif;
  font-size: 28px;
  color: var(--color-gold);
  margin-bottom: 8px;
}

.item-count {
  font-size: 11px;
  color: #666;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  margin-bottom: 40px;
}

/* ========== Empty State ========== */
.empty-cart {
  padding: 80px 20px;
}

.empty-icon-wrapper {
  color: #222;
  margin-bottom: 24px;
}

.empty-desc {
  color: #666;
  margin: 12px 0 40px;
}

.go-shop-btn {
  background: var(--gradient-gold);
  border: none;
  padding: 14px 40px;
  border-radius: 30px;
  color: #000;
  font-weight: 800;
  cursor: pointer;
}

/* ========== Cart List ========== */
.cart-container {
  display: flex;
  flex-direction: column;
  gap: 30px;
}

@media (min-width: 992px) {
  .cart-container {
    flex-direction: row;
    align-items: flex-start;
  }
  .cart-list { flex: 1; }
  .cart-summary-card { width: 400px; position: sticky; top: 100px; }
}

.cart-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.cart-item-card {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 20px;
  padding: 16px;
  display: flex;
  gap: 16px;
  transition: all 0.3s ease;
}

.cart-item-card:hover {
  border-color: rgba(212, 175, 55, 0.2);
}

.item-img-box {
  width: 90px;
  height: 90px;
  background: #111;
  border-radius: 12px;
  overflow: hidden;
  padding: 10px;
}

.img-cover {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.item-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.item-name {
  font-family: 'Playfair Display', serif;
  font-size: 16px;
  margin-bottom: 4px;
}

.item-price {
  font-size: 12px;
  color: #666;
}

.item-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
}

.qty-control {
  display: flex;
  align-items: center;
  background: #1a1a1a;
  padding: 4px;
  border-radius: 20px;
}

.qty-btn {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: none;
  background: transparent;
  color: #fff;
  cursor: pointer;
}

.qty-num {
  min-width: 30px;
  text-align: center;
  font-size: 13px;
  font-weight: 700;
}

.item-subtotal {
  font-weight: 700;
  color: var(--color-gold);
}

.remove-btn {
  background: none;
  border: none;
  color: #333;
  cursor: pointer;
  transition: color 0.3s ease;
}

.remove-btn:hover {
  color: #ff4d4d;
}

/* ========== Summary ========== */
.cart-summary-card {
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid rgba(255, 255, 255, 0.05);
  backdrop-filter: blur(20px);
  padding: 30px;
  border-radius: 24px;
}

.summary-title {
  font-size: 18px;
  margin-bottom: 24px;
  letter-spacing: 0.1em;
}

.summary-details {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.summary-row {
  display: flex;
  justify-content: space-between;
  font-size: 14px;
}

.label { color: #666; }
.val { font-weight: 600; }
.fee.free { color: var(--color-gold); }

.divider {
  height: 1px;
  background: rgba(255, 255, 255, 0.05);
  margin: 10px 0;
}

.summary-row.total {
  margin-top: 10px;
}

.total-price {
  font-size: 24px;
  color: var(--color-gold);
  font-weight: 300;
}

.checkout-btn {
  width: 100%;
  background: var(--gradient-gold);
  border: none;
  margin-top: 30px;
  padding: 16px;
  border-radius: 30px;
  color: #000;
  font-weight: 800;
  font-size: 14px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  cursor: pointer;
}
</style>
