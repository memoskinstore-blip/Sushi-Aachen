<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

const { t } = useI18n()
const router = useRouter()

function goToOrders() {
  router.push('/orders')
}

function goToHome() {
  router.push('/')
}
</script>

<template>
  <div class="success-page">
    <div class="success-content">
      <div class="glow-container">
        <div class="success-icon-premium">
          <svg width="60" height="60" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
            <polyline points="20 6 9 17 4 12"></polyline>
          </svg>
        </div>
      </div>
      
      <h1 class="premium-title">{{ t('order_success.title') }}</h1>
      <p class="premium-desc">{{ t('order_success.desc') }}</p>
      
      <div class="order-badge">
        <span class="l">{{ t('order_success.order_id') }}</span>
        <span class="v">#20241228001</span>
      </div>
      
      <div class="action-stack">
        <button class="gold-btn" @click="goToOrders">
          {{ t('order_success.view_order') }}
        </button>
        <button class="outline-btn" @click="goToHome">
          {{ t('order_success.continue') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.success-page {
  background-color: #050505;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 24px;
  color: #fff;
  font-family: 'Inter', sans-serif;
}

.success-content {
  text-align: center;
  max-width: 400px;
}

/* ========== 图标动画 ========== */
.glow-container {
  display: inline-block;
  margin-bottom: 40px;
  position: relative;
}

.success-icon-premium {
  width: 100px;
  height: 100px;
  border-radius: 50%;
  border: 1px solid var(--color-gold);
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--color-gold);
  background: rgba(212, 175, 55, 0.05);
  animation: iconPop 0.6s cubic-bezier(0.175, 0.885, 0.32, 1.275);
}

.glow-container::after {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  border-radius: 50%;
  box-shadow: 0 0 30px rgba(212, 175, 55, 0.3);
  animation: glowPulse 2s infinite;
}

@keyframes iconPop {
  0% { transform: scale(0.5); opacity: 0; }
  100% { transform: scale(1); opacity: 1; }
}

@keyframes glowPulse {
  0% { transform: scale(0.9); opacity: 0.5; }
  50% { transform: scale(1.1); opacity: 0.8; }
  100% { transform: scale(0.9); opacity: 0.5; }
}

/* ========== 文字 ========== */
.premium-title {
  font-family: 'Playfair Display', serif;
  font-size: 32px;
  margin-bottom: 12px;
  color: #fff;
  letter-spacing: -0.01em;
}

.premium-desc {
  color: #666;
  font-size: 14px;
  line-height: 1.6;
  margin-bottom: 40px;
}

.order-badge {
  display: inline-flex;
  flex-direction: column;
  gap: 4px;
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  padding: 16px 40px;
  border-radius: 16px;
  margin-bottom: 50px;
}

.order-badge .l {
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: #444;
}

.order-badge .v {
  font-size: 18px;
  font-weight: 700;
  letter-spacing: 0.05em;
  color: var(--color-gold);
}

/* ========== 按钮 ========== */
.action-stack {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.gold-btn {
  background: var(--gradient-gold);
  border: none;
  padding: 16px;
  border-radius: 30px;
  color: #000;
  font-weight: 800;
  font-size: 14px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  cursor: pointer;
  transition: all 0.3s ease;
}

.outline-btn {
  background: transparent;
  border: 1px solid #222;
  padding: 16px;
  border-radius: 30px;
  color: #888;
  font-weight: 700;
  font-size: 14px;
  cursor: pointer;
}

.gold-btn:active { transform: scale(0.98); }
</style>
