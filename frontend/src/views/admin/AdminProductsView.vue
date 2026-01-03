<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '../../services/api'

const { t, locale } = useI18n()

interface LocalizedText {
  de: string
  en: string
  zh: string
  [key: string]: string
}

interface Product {
  id: number
  name: LocalizedText
  description: LocalizedText
  original_price: number
  seckill_price: number | null
  stock_status: string
  activity_type: string
  activity_end_time: string | null
  stock: number
}

const products = ref<Product[]>([])
const loading = ref(true)
const showModal = ref(false)
const editingProduct = ref<Product | null>(null)

// 分页参数
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

// 筛选参数
const activityFilter = ref('')

const pageSizeOptions = [10, 20, 50, 100]

const form = ref({
  name: { de: '', en: '', zh: '' } as LocalizedText,
  description: { de: '', en: '', zh: '' } as LocalizedText,
  original_price: 0,
  seckill_price: null as number | null,
  stock: 0,
  activity_type: 'none',
  activity_end_time: ''
})

async function fetchProducts() {
  loading.value = true
  try {
    let url = `/api/admin/products?page=${page.value}&page_size=${pageSize.value}`
    if (activityFilter.value) {
      url += `&activity_type=${activityFilter.value}`
    }
    
    const response = await api.get(url)
    if (response.data) {
      products.value = response.data.products
      total.value = response.data.total
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function handlePageChange(newPage: number) {
  page.value = newPage
  fetchProducts()
}

function handlePageSizeChange() {
  page.value = 1
  fetchProducts()
}

function handleFilterChange() {
  page.value = 1
  fetchProducts()
}

function clearFilters() {
  activityFilter.value = ''
  page.value = 1
  fetchProducts()
}

function openCreateModal() {
  editingProduct.value = null
  form.value = {
    name: { de: '', en: '', zh: '' },
    description: { de: '', en: '', zh: '' },
    original_price: 0,
    seckill_price: null,
    stock: 0,
    activity_type: 'none',
    activity_end_time: ''
  }
  showModal.value = true
}

function openEditModal(product: Product) {
  editingProduct.value = product
  form.value = {
    name: { ...product.name },
    description: { ...product.description },
    original_price: product.original_price,
    seckill_price: product.seckill_price,
    stock: product.stock,
    activity_type: product.activity_type,
    activity_end_time: product.activity_end_time ? product.activity_end_time.split('T')[0]! : ''
  }
  showModal.value = true
}

async function saveProduct() {
  const url = editingProduct.value 
    ? `/api/admin/product/${editingProduct.value.id}`
    : '/api/admin/product'
  const method = editingProduct.value ? 'put' : 'post'
  
  try {
    const response = await api[method](url, form.value)
    
    if (response.status === 200 || response.status === 201) {
      showModal.value = false
      fetchProducts()
    }
  } catch (e) {
    console.error(e)
  }
}

async function deleteProduct(id: number) {
  if (!confirm(t('admin.confirm_delete'))) return
  
  try {
    await api.delete(`/api/admin/product/${id}`)
    fetchProducts()
  } catch (e) {
    console.error(e)
  }
}

function getProductName(product: Product) {
  return product.name[locale.value] || product.name['de'] || product.name['en'] || 'Unknown'
}

function formatPrice(price: number) {
  return new Intl.NumberFormat('de-DE', { style: 'currency', currency: 'EUR' }).format(price)
}

function getActivityBadgeClass(activityType: string) {
  if (activityType === 'seckill') return 'error'
  if (activityType === 'group_buy') return 'info'
  return 'success'
}

function getActivityLabel(activityType: string) {
  const labels: Record<string, string> = {
    none: '正常',
    seckill: '秒杀',
    group_buy: '团购'
  }
  return labels[activityType] || activityType
}

function handleLogout() {
  localStorage.removeItem('admin_token')
  localStorage.removeItem('admin_user')
  window.location.href = '/admin/login'
}

const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

onMounted(fetchProducts)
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
          <h2>{{ t('nav.products') }}</h2>
          <div class="header-actions">
            <span class="product-count">{{ t('common.total') }}: {{ total }}</span>
          </div>
        </div>
        
        <!-- 筛选区域 -->
        <div class="filter-bar">
          <div class="filter-row">
            <div class="filter-group">
              <label>{{ t('product.activity_type') }}</label>
              <select v-model="activityFilter" @change="handleFilterChange" class="admin-select">
                <option value="">全部</option>
                <option value="none">正常</option>
                <option value="seckill">秒杀</option>
                <option value="group_buy">团购</option>
              </select>
            </div>
            
            <button @click="clearFilters" class="admin-btn admin-btn-secondary" :disabled="!activityFilter">
              {{ t('common.clear') }}
            </button>
            
            <div class="filter-spacer"></div>
            
            <button @click="openCreateModal" class="admin-btn admin-btn-primary">
              + {{ t('admin.create_product') }}
            </button>
          </div>
        </div>
        
        <div v-if="loading" class="admin-loading">{{ t('common.loading') }}</div>
        
        <div v-else class="table-responsive">
          <table class="admin-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>{{ t('product.name') }}</th>
                <th>{{ t('product.price') }}</th>
                <th>{{ t('product.stock') }}</th>
                <th>{{ t('product.activity') }}</th>
                <th>{{ t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="product in products" :key="product.id">
                <td class="product-id">{{ product.id }}</td>
                <td>
                  <div class="product-info">
                    <span class="product-name">{{ getProductName(product) }}</span>
                  </div>
                </td>
                <td class="price-cell">
                  <span v-if="product.seckill_price" class="original-price">{{ formatPrice(product.original_price) }}</span>
                  <span class="current-price">{{ formatPrice(product.seckill_price || product.original_price) }}</span>
                </td>
                <td>
                  <span :class="['stock-badge', product.stock > 10 ? 'in-stock' : product.stock > 0 ? 'low-stock' : 'out-of-stock']">
                    {{ product.stock }}
                  </span>
                </td>
                <td>
                  <span :class="['admin-badge', 'admin-badge-' + getActivityBadgeClass(product.activity_type)]">
                    {{ getActivityLabel(product.activity_type) }}
                  </span>
                </td>
                <td>
                  <button @click="openEditModal(product)" class="admin-btn admin-btn-secondary btn-sm">{{ t('common.edit') }}</button>
                  <button @click="deleteProduct(product.id)" class="admin-btn admin-btn-danger btn-sm">{{ t('common.delete') }}</button>
                </td>
              </tr>
            </tbody>
          </table>
          
          <div v-if="products.length === 0" class="admin-empty">
            <div class="admin-empty-icon">📦</div>
            <p>{{ t('common.no_results') }}</p>
          </div>
        </div>
        
        <!-- 分页 -->
        <div v-if="total > 0" class="pagination">
          <div class="pagination-info">
            {{ t('common.showing') }} {{ (page - 1) * pageSize + 1 }} - {{ Math.min(page * pageSize, total) }} {{ t('common.of') }} {{ total }}
          </div>
          <div class="pagination-controls">
            <select v-model="pageSize" @change="handlePageSizeChange" class="admin-select page-size-select">
              <option v-for="size in pageSizeOptions" :key="size" :value="size">{{ size }}/{{ t('common.page') }}</option>
            </select>
            <button 
              @click="handlePageChange(1)" 
              class="pagination-btn" 
              :disabled="page === 1"
              title="首页"
            >««</button>
            <button 
              @click="handlePageChange(page - 1)" 
              class="pagination-btn" 
              :disabled="page === 1"
              title="上一页"
            >«</button>
            
            <span class="pagination-page">{{ page }} / {{ totalPages }}</span>
            
            <button 
              @click="handlePageChange(page + 1)" 
              class="pagination-btn" 
              :disabled="page >= totalPages"
              title="下一页"
            >»</button>
            <button 
              @click="handlePageChange(totalPages)" 
              class="pagination-btn" 
              :disabled="page >= totalPages"
              title="末页"
            >»»</button>
          </div>
        </div>
      </div>
    </div>
    
    <!-- Modal -->
    <div v-if="showModal" class="admin-modal-overlay" @click.self="showModal = false">
      <div class="admin-modal admin-modal-lg">
        <div class="admin-modal-header">
          <h3>{{ editingProduct ? t('admin.edit_product') : t('admin.create_product') }}</h3>
          <button class="admin-modal-close" @click="showModal = false">&times;</button>
        </div>
        
        <form @submit.prevent="saveProduct" class="admin-form">
          <div class="form-tabs">
            <div class="form-section">
              <h4>🇩🇪 Deutsch</h4>
              <div class="admin-form-group">
                <label class="admin-label">{{ t('product.name') }} (DE)</label>
                <input v-model="form.name.de" type="text" class="admin-input" required />
              </div>
              <div class="admin-form-group">
                <label class="admin-label">{{ t('product.description') }} (DE)</label>
                <textarea v-model="form.description.de" class="admin-input" rows="2"></textarea>
              </div>
            </div>
            
            <div class="form-section">
              <h4>🇬🇧 English</h4>
              <div class="admin-form-group">
                <label class="admin-label">{{ t('product.name') }} (EN)</label>
                <input v-model="form.name.en" type="text" class="admin-input" required />
              </div>
              <div class="admin-form-group">
                <label class="admin-label">{{ t('product.description') }} (EN)</label>
                <textarea v-model="form.description.en" class="admin-input" rows="2"></textarea>
              </div>
            </div>
            
            <div class="form-section">
              <h4>🇨🇳 中文</h4>
              <div class="admin-form-group">
                <label class="admin-label">{{ t('product.name') }} (ZH)</label>
                <input v-model="form.name.zh" type="text" class="admin-input" required />
              </div>
              <div class="admin-form-group">
                <label class="admin-label">{{ t('product.description') }} (ZH)</label>
                <textarea v-model="form.description.zh" class="admin-input" rows="2"></textarea>
              </div>
            </div>
          </div>
          
          <div class="form-row">
            <div class="admin-form-group">
              <label class="admin-label">{{ t('product.original_price') }}</label>
              <input v-model.number="form.original_price" type="number" step="0.01" class="admin-input" required />
            </div>
            <div class="admin-form-group">
              <label class="admin-label">{{ t('product.seckill_price') }}</label>
              <input v-model.number="form.seckill_price" type="number" step="0.01" class="admin-input" />
            </div>
          </div>
          
          <div class="form-row">
            <div class="admin-form-group">
              <label class="admin-label">{{ t('product.stock') }}</label>
              <input v-model.number="form.stock" type="number" class="admin-input" required />
            </div>
            <div class="admin-form-group">
              <label class="admin-label">{{ t('product.activity_type') }}</label>
              <select v-model="form.activity_type" class="admin-select">
                <option value="none">正常</option>
                <option value="seckill">秒杀</option>
                <option value="group_buy">团购</option>
              </select>
            </div>
          </div>
          
          <div class="admin-form-group">
            <label class="admin-label">{{ t('product.activity_end_time') }}</label>
            <input v-model="form.activity_end_time" type="datetime-local" class="admin-input" />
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
.filter-bar {
  background: #f8f9fa;
  padding: 16px;
  border-radius: 8px;
  margin-bottom: 16px;
}

.filter-row {
  display: flex;
  gap: 16px;
  align-items: flex-end;
  flex-wrap: wrap;
}

.filter-group {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.filter-group label {
  font-size: 12px;
  color: #666;
  font-weight: 500;
}

.filter-spacer {
  flex: 1;
}

.table-responsive {
  overflow-x: auto;
}

.product-id {
  font-family: 'SF Mono', Monaco, monospace;
  color: #999;
}

.product-info {
  display: flex;
  flex-direction: column;
}

.product-name {
  font-weight: 500;
  color: #333;
}

.price-cell {
  display: flex;
  flex-direction: column;
}

.original-price {
  text-decoration: line-through;
  color: #999;
  font-size: 12px;
}

.current-price {
  font-weight: 600;
  color: #4caf50;
}

.stock-badge {
  display: inline-block;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
}

.stock-badge.in-stock {
  background: #e8f5e9;
  color: #4caf50;
}

.stock-badge.low-stock {
  background: #fff3e0;
  color: #ff9800;
}

.stock-badge.out-of-stock {
  background: #ffebee;
  color: #f44336;
}

.btn-sm {
  padding: 6px 12px;
  font-size: 12px;
  margin-right: 4px;
}

.admin-modal-lg {
  max-width: 600px;
}

.form-tabs {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-section {
  padding: 16px;
  background: #f8f8f8;
  border-radius: 8px;
}

.form-section h4 {
  margin: 0 0 12px;
  font-size: 14px;
  color: #666;
}

.admin-form-group {
  margin-bottom: 12px;
}

.admin-form-group:last-child {
  margin-bottom: 0;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.admin-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding-top: 16px;
  border-top: 1px solid #eee;
  margin-top: 16px;
}

.pagination {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 0;
  border-top: 1px solid #eee;
  margin-top: 16px;
}

.pagination-info {
  color: #666;
  font-size: 14px;
}

.pagination-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.page-size-select {
  width: auto;
  min-width: 100px;
}

.pagination-btn {
  padding: 8px 12px;
  border: 1px solid #ddd;
  background: white;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.2s;
}

.pagination-btn:hover:not(:disabled) {
  border-color: #ff6b35;
  color: #ff6b35;
}

.pagination-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.pagination-page {
  padding: 0 12px;
  color: #666;
}

@media (max-width: 768px) {
  .filter-row {
    flex-direction: column;
    align-items: stretch;
  }
  
  .form-row {
    grid-template-columns: 1fr;
  }
  
  .pagination {
    flex-direction: column;
    gap: 12px;
  }
  
  .pagination-controls {
    justify-content: center;
  }
}
</style>