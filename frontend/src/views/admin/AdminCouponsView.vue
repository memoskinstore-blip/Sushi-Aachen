<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '../../services/api'

const { t } = useI18n()

interface Coupon {
  id: number
  code: string
  name: string
  type: string
  value: number
  min_order_amount: number
  max_discount: number | null
  valid_from: string
  valid_until: string
  max_usage: number
  current_usage: number
  is_active: boolean
}

const coupons = ref<Coupon[]>([])
const loading = ref(true)
const showModal = ref(false)
const editingCoupon = ref<Coupon | null>(null)
const form = ref({
  code: '',
  name: '',
  type: 'PERCENTAGE',
  value: 0,
  min_order_amount: 0,
  max_discount: null as number | null,
  valid_from: '',
  valid_until: '',
  max_usage: 100
})

async function fetchCoupons() {
  loading.value = true
  try {
    const response = await api.get('/api/admin/coupons')
    if (response.data) {
      coupons.value = response.data.coupons
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function openCreateModal() {
  editingCoupon.value = null
  form.value = {
    code: '',
    name: '',
    type: 'PERCENTAGE',
    value: 0,
    min_order_amount: 0,
    max_discount: null,
    valid_from: '',
    valid_until: '',
    max_usage: 100
  }
  showModal.value = true
}

function openEditModal(coupon: Coupon) {
  editingCoupon.value = coupon
  form.value = {
    code: coupon.code,
    name: coupon.name,
    type: coupon.type,
    value: coupon.value,
    min_order_amount: coupon.min_order_amount,
    max_discount: coupon.max_discount,
    valid_from: coupon.valid_from ? coupon.valid_from.split('T')[0]! : '',
    valid_until: coupon.valid_until ? coupon.valid_until.split('T')[0]! : '',
    max_usage: coupon.max_usage
  }
  showModal.value = true
}

async function saveCoupon() {
  const url = editingCoupon.value 
    ? `/api/admin/coupon/${editingCoupon.value.id}`
    : '/api/admin/coupon'
  const method = editingCoupon.value ? 'put' : 'post'
  
  try {
    const response = await api[method](url, form.value)
    
    if (response.status === 200 || response.status === 201) {
      showModal.value = false
      fetchCoupons()
    } else {
      const data = response.data
      alert(data.error || t('common.error'))
    }
  } catch (e) {
    console.error(e)
  }
}

async function toggleCoupon(coupon: Coupon) {
  try {
    await api.put(`/api/admin/coupon/${coupon.id}`, { is_active: !coupon.is_active })
    fetchCoupons()
  } catch (e) {
    console.error(e)
  }
}

async function deleteCoupon(id: number) {
  if (!confirm(t('admin.confirm_delete'))) return
  
  try {
    await api.delete(`/api/admin/coupon/${id}`)
    fetchCoupons()
  } catch (e) {
    console.error(e)
  }
}

function formatPrice(price: number | null) {
  if (price === null) return '-'
  return new Intl.NumberFormat('de-DE', { style: 'currency', currency: 'EUR' }).format(price)
}

function formatDate(date: string) {
  return new Date(date).toLocaleDateString('de-DE')
}

function handleLogout() {
  localStorage.removeItem('admin_token')
  localStorage.removeItem('admin_user')
  window.location.href = '/admin/login'
}

onMounted(fetchCoupons)
</script>

<template>
  <div class="admin-page">
    <header class="admin-header">
      <h1>🍣 Sushi Aachen - Admin</h1>
      <a href="#" @click.prevent="handleLogout">退出管理</a>
    </header>
    
    <div class="admin-container">
      <div class="admin-card">
        <div class="admin-card-header">
          <h2>{{ t('nav.coupons') }}</h2>
          <button @click="openCreateModal" class="admin-btn admin-btn-primary">{{ t('admin.create_coupon') }}</button>
        </div>
        
        <div v-if="loading" class="admin-loading">{{ t('common.loading') }}</div>
        
        <div v-else class="coupons-grid">
          <div v-for="coupon in coupons" :key="coupon.id" class="coupon-card">
            <div class="coupon-header">
              <span class="coupon-code">{{ coupon.code }}</span>
              <span :class="['admin-badge', coupon.is_active ? 'admin-badge-success' : 'admin-badge-error']">
                {{ coupon.is_active ? t('coupon.active') : t('coupon.inactive') }}
              </span>
            </div>
            
            <h3 style="margin: 0 0 12px; color: #333;">{{ coupon.name }}</h3>
            
            <div class="coupon-value">
              <span class="value">{{ coupon.type === 'PERCENTAGE' ? coupon.value : formatPrice(coupon.value) }}</span>
              <span v-if="coupon.type === 'PERCENTAGE'">% Rabatt</span>
            </div>
            
            <div class="coupon-details">
              <div class="detail">
                <span>{{ t('coupon.min_order') }}:</span>
                <span>{{ formatPrice(coupon.min_order_amount) }}</span>
              </div>
              <div class="detail" v-if="coupon.type === 'PERCENTAGE' && coupon.max_discount">
                <span>{{ t('coupon.max_discount') }}:</span>
                <span>{{ formatPrice(coupon.max_discount) }}</span>
              </div>
              <div class="detail">
                <span>{{ t('coupon.valid_until') }}:</span>
                <span>{{ formatDate(coupon.valid_until) }}</span>
              </div>
              <div class="detail">
                <span>{{ t('coupon.usage') }}:</span>
                <span>{{ coupon.current_usage }} / {{ coupon.max_usage }}</span>
              </div>
            </div>
            
            <div class="coupon-actions">
              <button @click="openEditModal(coupon)" class="admin-btn admin-btn-secondary">{{ t('common.edit') }}</button>
              <button @click="toggleCoupon(coupon)" class="admin-btn admin-btn-secondary">
                {{ coupon.is_active ? t('coupon.deactivate') : t('coupon.activate') }}
              </button>
              <button @click="deleteCoupon(coupon.id)" class="admin-btn admin-btn-danger">{{ t('common.delete') }}</button>
            </div>
          </div>
          
          <div v-if="coupons.length === 0" class="admin-empty">
            <div class="admin-empty-icon">🎫</div>
            <p>{{ t('admin.no_coupons') }}</p>
          </div>
        </div>
      </div>
    </div>
    
    <!-- Modal -->
    <div v-if="showModal" class="admin-modal-overlay" @click.self="showModal = false">
      <div class="admin-modal">
        <div class="admin-modal-header">
          <h3>{{ editingCoupon ? t('admin.edit_coupon') : t('admin.create_coupon') }}</h3>
          <button class="admin-modal-close" @click="showModal = false">&times;</button>
        </div>
        
        <form @submit.prevent="saveCoupon">
          <div class="admin-form-group">
            <label class="admin-label">{{ t('coupon.code') }}</label>
            <input v-model="form.code" class="admin-input" required :disabled="!!editingCoupon" />
          </div>
          
          <div class="admin-form-group">
            <label class="admin-label">{{ t('coupon.name') }}</label>
            <input v-model="form.name" class="admin-input" required />
          </div>
          
          <div class="form-row">
            <div class="admin-form-group">
              <label class="admin-label">{{ t('coupon.type') }}</label>
              <select v-model="form.type" class="admin-select">
                <option value="PERCENTAGE">{{ t('coupon.percentage') }}</option>
                <option value="FIXED">{{ t('coupon.fixed') }}</option>
              </select>
            </div>
            <div class="admin-form-group">
              <label class="admin-label">{{ t('coupon.value') }}</label>
              <input v-model.number="form.value" type="number" step="0.01" class="admin-input" required />
            </div>
          </div>
          
          <div class="form-row">
            <div class="admin-form-group">
              <label class="admin-label">{{ t('coupon.min_order') }}</label>
              <input v-model.number="form.min_order_amount" type="number" step="0.01" class="admin-input" />
            </div>
            <div class="admin-form-group" v-if="form.type === 'PERCENTAGE'">
              <label class="admin-label">{{ t('coupon.max_discount') }}</label>
              <input v-model.number="form.max_discount" type="number" step="0.01" class="admin-input" />
            </div>
          </div>
          
          <div class="form-row">
            <div class="admin-form-group">
              <label class="admin-label">{{ t('coupon.valid_from') }}</label>
              <input v-model="form.valid_from" type="date" class="admin-input" required />
            </div>
            <div class="admin-form-group">
              <label class="admin-label">{{ t('coupon.valid_until') }}</label>
              <input v-model="form.valid_until" type="date" class="admin-input" required />
            </div>
          </div>
          
          <div class="admin-form-group">
            <label class="admin-label">{{ t('coupon.max_usage') }}</label>
            <input v-model.number="form.max_usage" type="number" class="admin-input" />
          </div>
          
          <div class="admin-modal-actions">
            <button type="button" @click="showModal = false" class="admin-btn admin-btn-secondary">{{ t('common.cancel') }}</button>
            <button type="submit" class="admin-btn admin-btn-primary">{{ t('common.save') }}</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<style scoped>
.coupons-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.coupon-card {
  background: #f8f8f8;
  border-radius: 12px;
  padding: 20px;
}

.coupon-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.coupon-code {
  font-family: monospace;
  font-size: 18px;
  font-weight: bold;
  color: #ff6b35;
}

.coupon-value {
  font-size: 28px;
  font-weight: bold;
  color: #ff6b35;
  margin-bottom: 16px;
}

.coupon-value .value {
  font-size: 36px;
}

.coupon-details {
  background: white;
  padding: 12px;
  border-radius: 8px;
  margin-bottom: 16px;
}

.detail {
  display: flex;
  justify-content: space-between;
  padding: 4px 0;
  font-size: 13px;
}

.detail span:first-child {
  color: #666;
}

.coupon-actions {
  display: flex;
  gap: 8px;
}

.coupon-actions .admin-btn {
  flex: 1;
  padding: 8px;
  font-size: 12px;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}
</style>