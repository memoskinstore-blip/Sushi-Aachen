<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

const { t } = useI18n()
const router = useRouter()

const orders = ref([
  {
    id: '20241228001',
    date: '2024-12-28',
    status: 'delivered',
    items: [
      { name: '三文鱼刺身', price: 15.90, quantity: 2 },
      { name: '加州卷', price: 8.50, quantity: 1 }
    ],
    total: 40.30
  },
  {
    id: '20241227002',
    date: '2024-12-27',
    status: 'delivered',
    items: [
      { name: '虾天妇罗', price: 12.00, quantity: 1 },
      { name: '味增汤', price: 3.50, quantity: 2 }
    ],
    total: 19.00
  }
])

const statusText: Record<string, string> = {
  pending: '待处理',
  preparing: '准备中',
  delivery: '配送中',
  delivered: '已完成',
  cancelled: '已取消'
}

function getStatusClass(status: string) {
  const classes: Record<string, string> = {
    pending: 'status-pending',
    preparing: 'status-preparing',
    delivery: 'status-delivery',
    delivered: 'status-delivered',
    cancelled: 'status-cancelled'
  }
  return classes[status] || ''
}
</script>

<template>
  <div class="orders-page">
    <header class="page-header text-center">
      <h1 class="premium-title">{{ t('nav.orders') }}</h1>
      <div class="header-line"></div>
    </header>

    <div class="orders-container">
      <div class="orders-list" v-if="orders.length > 0">
        <div v-for="order in orders" :key="order.id" class="order-card-premium">
          <div class="card-header">
            <div class="order-info">
              <span class="id-label">{{ t('order_success.order_id') }}</span>
              <span class="id-val">#{{ order.id }}</span>
            </div>
            <div :class="['status-tag', getStatusClass(order.status)]">
              {{ statusText[order.status] }}
            </div>
          </div>

          <div class="order-date-row">{{ order.date }}</div>

          <div class="item-summary">
            <div v-for="(item, index) in order.items" :key="index" class="item-line">
              <span class="qty">x{{ item.quantity }}</span>
              <span class="name">{{ item.name }}</span>
              <span class="price">€{{ (item.price * item.quantity).toFixed(2) }}</span>
            </div>
          </div>

          <div class="card-footer">
            <div class="total-box">
              <span class="l">{{ t('common.total') }}</span>
              <span class="v">€{{ order.total.toFixed(2) }}</span>
            </div>
            <button class="details-btn" @click="router.push(`/orders/${order.id}`)">
              {{ t('common.details') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="empty-orders">
        <div class="empty-visual">
          <svg width="60" height="60" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
            <rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect>
            <line x1="8" y1="10" x2="16" y2="10"></line>
            <line x1="8" y1="14" x2="16" y2="14"></line>
            <line x1="8" y1="18" x2="16" y2="18"></line>
          </svg>
        </div>
        <h3>{{ t('order_success.no_orders') || 'No Orders Yet' }}</h3>
        <p>{{ t('order_success.no_orders_desc') || 'Your order history will appear here.' }}</p>
        <button class="shop-now-btn" @click="router.push('/menu')">{{ t('nav.menu') }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.orders-page {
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
}

.header-line {
  width: 40px;
  height: 2px;
  background: var(--color-gold);
  margin: 12px auto 40px;
}

.orders-container {
  max-width: 600px;
  margin: 0 auto;
}

/* ========== 订单卡片 ========== */
.orders-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.order-card-premium {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 20px;
  padding: 24px;
  transition: all 0.3s ease;
}

.order-card-premium:hover {
  border-color: rgba(212, 175, 55, 0.2);
  transform: translateY(-2px);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 8px;
}

.order-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.id-label { font-size: 10px; color: #444; text-transform: uppercase; letter-spacing: 0.1em; }
.id-val { font-family: 'Playfair Display', serif; font-size: 18px; color: #fff; }

.status-tag {
  font-size: 10px;
  padding: 4px 12px;
  border-radius: 20px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.status-pending { background: rgba(255, 154, 61, 0.1); color: #FF9A3D; }
.status-preparing { background: rgba(33, 150, 243, 0.1); color: #2196F3; }
.status-delivery { background: rgba(156, 39, 176, 0.1); color: #9C27B0; }
.status-delivered { background: rgba(76, 175, 80, 0.1); color: #4CAF50; border: 1px solid rgba(76, 175, 80, 0.2); }
.status-cancelled { background: rgba(244, 67, 54, 0.1); color: #FF4D4D; }

.order-date-row {
  font-size: 12px;
  color: #666;
  margin-bottom: 24px;
}

.item-summary {
  border-top: 1px solid rgba(255, 255, 255, 0.03);
  padding: 16px 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.item-line {
  display: flex;
  gap: 12px;
  font-size: 13px;
}

.item-line .qty { color: var(--color-gold); font-weight: 700; }
.item-line .name { flex: 1; color: #888; }
.item-line .price { color: #fff; font-weight: 600; }

.card-footer {
  margin-top: 16px;
  padding-top: 20px;
  border-top: 1px solid rgba(255, 255, 255, 0.03);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.total-box { display: flex; align-items: baseline; gap: 8px; }
.total-box .l { font-size: 12px; color: #666; }
.total-box .v { font-size: 22px; color: var(--color-gold); font-weight: 300; }

.details-btn {
  background: #111;
  border: 1px solid #222;
  color: #fff;
  padding: 8px 20px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
}

.details-btn:hover { border-color: var(--color-gold); }

/* ========== 空状态 ========== */
.empty-orders {
  text-align: center;
  padding: 100px 20px;
}

.empty-visual { color: #222; margin-bottom: 24px; }
.empty-orders h3 { font-size: 20px; margin-bottom: 8px; }
.empty-orders p { color: #666; font-size: 14px; margin-bottom: 40px; }

.shop-now-btn {
  background: var(--gradient-gold);
  border: none;
  padding: 14px 40px;
  border-radius: 30px;
  color: #000;
  font-weight: 800;
  cursor: pointer;
}
</style>
