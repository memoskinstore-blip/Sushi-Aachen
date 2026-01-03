<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

interface Stats {
  today_orders: number
  today_revenue: number
  total_orders: number
  total_revenue: number
}

const stats = ref<Stats>({
  today_orders: 0,
  today_revenue: 0,
  total_orders: 0,
  total_revenue: 0
})
const loading = ref(true)

onMounted(async () => {
  try {
    const token = localStorage.getItem('admin_token')
    const response = await fetch('/api/admin/stats', {
      headers: { 'Authorization': `Bearer ${token}` }
    })
    if (response.ok) {
      stats.value = await response.json()
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
})

function formatCurrency(amount: number) {
  return new Intl.NumberFormat('de-DE', { style: 'currency', currency: 'EUR' }).format(amount)
}

function handleLogout() {
  localStorage.removeItem('admin_token')
  localStorage.removeItem('admin_user')
  window.location.href = '/admin/login'
}
</script>

<template>
  <div class="admin-page">
    <header class="admin-header">
      <h1>🍣 Sushi Aachen - Admin</h1>
      <a href="#" @click.prevent="handleLogout">退出管理</a>
    </header>
    
    <div class="admin-container">
      <h2 style="margin: 0 0 20px; color: #333;">{{ t('nav.dashboard') }}</h2>
      
      <div v-if="loading" class="admin-loading">{{ t('common.loading') }}</div>
      
      <div v-else class="admin-stats-grid">
        <div class="admin-stat-card">
          <div class="stat-icon">📦</div>
          <div class="stat-value">{{ stats.today_orders }}</div>
          <div class="stat-label">{{ t('stats.today_orders') }}</div>
        </div>
        
        <div class="admin-stat-card">
          <div class="stat-icon">💰</div>
          <div class="stat-value">{{ formatCurrency(stats.today_revenue) }}</div>
          <div class="stat-label">{{ t('stats.today_revenue') }}</div>
        </div>
        
        <div class="admin-stat-card">
          <div class="stat-icon">📊</div>
          <div class="stat-value">{{ stats.total_orders }}</div>
          <div class="stat-label">{{ t('stats.total_orders') }}</div>
        </div>
        
        <div class="admin-stat-card">
          <div class="stat-icon">💵</div>
          <div class="stat-value">{{ formatCurrency(stats.total_revenue) }}</div>
          <div class="stat-label">{{ t('stats.total_revenue') }}</div>
        </div>
      </div>
      
      <div class="admin-card">
        <h3 style="margin: 0 0 16px; color: #333;">{{ t('admin.quick_actions') }}</h3>
        <div class="actions-grid">
          <router-link to="/admin/products" class="action-card">
            <span class="action-icon">🍣</span>
            <span>{{ t('nav.products') }}</span>
          </router-link>
          <router-link to="/admin/orders" class="action-card">
            <span class="action-icon">📋</span>
            <span>{{ t('nav.orders') }}</span>
          </router-link>
          <router-link to="/admin/coupons" class="action-card">
            <span class="action-icon">🎫</span>
            <span>{{ t('nav.coupons') }}</span>
          </router-link>
          <router-link to="/admin/payment-methods" class="action-card">
            <span class="action-icon">💳</span>
            <span>{{ t('nav.payment_methods') }}</span>
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
}

.stat-icon {
  font-size: 32px;
  margin-bottom: 12px;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #ff6b35;
}

.stat-label {
  color: #666;
  margin-top: 8px;
  font-size: 14px;
}

.actions-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 16px;
}

.action-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 24px;
  background: #f8f8f8;
  border-radius: 12px;
  text-decoration: none;
  color: #333;
  transition: transform 0.2s, background 0.2s;
}

.action-card:hover {
  transform: translateY(-4px);
  background: #f0f0f0;
}

.action-icon {
  font-size: 36px;
}
</style>
