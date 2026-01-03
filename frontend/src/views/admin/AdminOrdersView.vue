<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

interface OrderListItem {
  order_id: number
  order_no: string
  user_id: string
  status: string
  payment_method: string
  total_amount: number
  created_at: string
  paid_at: string | null
  customer_info: {
    name: string
    phone: string
    email: string
  }
}

const orders = ref<OrderListItem[]>([])
const loading = ref(true)
const selectedOrder = ref<OrderListItem | null>(null)

// 分页参数
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

// 筛选参数
const statusFilter = ref('')
const startDate = ref('')
const endDate = ref('')

const pageSizeOptions = [10, 20, 50, 100]

async function fetchOrders() {
  loading.value = true
  try {
    const token = localStorage.getItem('admin_token')
    let url = `/api/admin/orders?page=${page.value}&page_size=${pageSize.value}`
    if (statusFilter.value) {
      url += `&status=${statusFilter.value}`
    }
    if (startDate.value) {
      url += `&start_date=${startDate.value}`
    }
    if (endDate.value) {
      url += `&end_date=${endDate.value}`
    }
    
    const response = await fetch(url, {
      headers: { 'Authorization': `Bearer ${token}` }
    })
    if (response.ok) {
      const data = await response.json()
      orders.value = data.orders
      total.value = data.total
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function handlePageChange(newPage: number) {
  page.value = newPage
  fetchOrders()
}

function handlePageSizeChange() {
  page.value = 1
  fetchOrders()
}

function handleFilterChange() {
  page.value = 1
  fetchOrders()
}

function clearFilters() {
  statusFilter.value = ''
  startDate.value = ''
  endDate.value = ''
  page.value = 1
  fetchOrders()
}

function viewOrder(order: OrderListItem) {
  selectedOrder.value = order
}

async function updateStatus(orderId: number, newStatus: string) {
  try {
    const token = localStorage.getItem('admin_token')
    await fetch(`/api/admin/order/${orderId}/status`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`
      },
      body: JSON.stringify({ status: newStatus })
    })
    selectedOrder.value = null
    fetchOrders()
  } catch (e) {
    console.error(e)
  }
}

function formatPrice(price: number) {
  return new Intl.NumberFormat('de-DE', { style: 'currency', currency: 'EUR' }).format(price)
}

function formatDate(date: string) {
  return new Date(date).toLocaleString('de-DE')
}

function formatDateOnly(date: string) {
  return new Date(date).toLocaleDateString('de-DE')
}

function getStatusClass(status: string) {
  const classes: Record<string, string> = {
    PENDING: 'warning',
    PROCESSING: 'info',
    PAID: 'success',
    READY: 'success',
    COMPLETED: 'success',
    CANCELLED: 'error',
    CANCELLED_TIMEOUT: 'error'
  }
  return classes[status] || 'info'
}

function getPaymentMethodLabel(method: string) {
  const labels: Record<string, string> = {
    paypal: 'PayPal',
    cash: 'Barzahlung',
    wechat: 'WeChat',
    alipay: 'Alipay'
  }
  return labels[method] || method
}

function canUpdateStatus(order: OrderListItem, newStatus: string) {
  const validTransitions: Record<string, string[]> = {
    PENDING: ['PROCESSING', 'CANCELLED'],
    PROCESSING: ['READY', 'COMPLETED', 'CANCELLED'],
    PAID: ['PROCESSING'],
    READY: ['COMPLETED']
  }
  return validTransitions[order.status]?.includes(newStatus) || false
}

function handleLogout() {
  localStorage.removeItem('admin_token')
  localStorage.removeItem('admin_user')
  window.location.href = '/admin/login'
}

const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

onMounted(fetchOrders)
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
          <h2>{{ t('nav.orders') }}</h2>
          <div class="header-actions">
            <span class="order-count">{{ t('common.total') }}: {{ total }}</span>
          </div>
        </div>
        
        <!-- 筛选区域 -->
        <div class="filter-bar">
          <div class="filter-row">
            <div class="filter-group">
              <label>{{ t('order.status') }}</label>
              <select v-model="statusFilter" @change="handleFilterChange" class="admin-select">
                <option value="">{{ t('admin.all_status') }}</option>
                <option value="PENDING">PENDING</option>
                <option value="PROCESSING">PROCESSING</option>
                <option value="PAID">PAID</option>
                <option value="READY">READY</option>
                <option value="COMPLETED">COMPLETED</option>
                <option value="CANCELLED">CANCELLED</option>
              </select>
            </div>
            
            <div class="filter-group">
              <label>{{ t('order.created_at') }}</label>
              <div class="date-range">
                <input v-model="startDate" type="date" @change="handleFilterChange" class="admin-input" />
                <span>-</span>
                <input v-model="endDate" type="date" @change="handleFilterChange" class="admin-input" />
              </div>
            </div>
            
            <button @click="clearFilters" class="admin-btn admin-btn-secondary" :disabled="!statusFilter && !startDate && !endDate">
              {{ t('common.clear') }}
            </button>
          </div>
        </div>
        
        <div v-if="loading" class="admin-loading">{{ t('common.loading') }}</div>
        
        <div v-else class="table-responsive">
          <table class="admin-table">
            <thead>
              <tr>
                <th>{{ t('order.order_no') }}</th>
                <th>{{ t('order.customer') }}</th>
                <th>{{ t('order.amount') }}</th>
                <th>{{ t('order.status') }}</th>
                <th>{{ t('order.payment_method') }}</th>
                <th>{{ t('order.created_at') }}</th>
                <th>{{ t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="order in orders" :key="order.order_id">
                <td class="order-no">{{ order.order_no }}</td>
                <td>
                  <div class="customer-info">
                    <span class="customer-name">{{ order.customer_info?.name || order.user_id }}</span>
                    <span class="customer-phone">{{ order.customer_info?.phone || '' }}</span>
                  </div>
                </td>
                <td class="amount">{{ formatPrice(order.total_amount) }}</td>
                <td>
                  <span :class="['admin-badge', 'admin-badge-' + getStatusClass(order.status)]">{{ order.status }}</span>
                </td>
                <td>{{ getPaymentMethodLabel(order.payment_method) }}</td>
                <td class="date">{{ formatDateOnly(order.created_at) }}</td>
                <td>
                  <button @click="viewOrder(order)" class="admin-btn admin-btn-secondary btn-sm">{{ t('common.view') }}</button>
                </td>
              </tr>
            </tbody>
          </table>
          
          <div v-if="orders.length === 0" class="admin-empty">
            <div class="admin-empty-icon">📋</div>
            <p>{{ t('admin.no_orders') }}</p>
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
    
    <!-- Order Detail Modal -->
    <div v-if="selectedOrder" class="admin-modal-overlay" @click.self="selectedOrder = null">
      <div class="admin-modal">
        <div class="admin-modal-header">
          <h3>{{ t('order.order_detail') }}: {{ selectedOrder.order_no }}</h3>
          <button class="admin-modal-close" @click="selectedOrder = null">&times;</button>
        </div>
        
        <div class="order-info">
          <div class="info-row">
            <span>{{ t('order.customer') }}:</span>
            <span>{{ selectedOrder.customer_info?.name }}</span>
          </div>
          <div class="info-row">
            <span>{{ t('order.phone') }}:</span>
            <span>{{ selectedOrder.customer_info?.phone || '-' }}</span>
          </div>
          <div class="info-row">
            <span>{{ t('order.email') }}:</span>
            <span>{{ selectedOrder.customer_info?.email || '-' }}</span>
          </div>
          <div class="info-row">
            <span>{{ t('order.amount') }}:</span>
            <span class="highlight">{{ formatPrice(selectedOrder.total_amount) }}</span>
          </div>
          <div class="info-row">
            <span>{{ t('order.payment_method') }}:</span>
            <span>{{ getPaymentMethodLabel(selectedOrder.payment_method) }}</span>
          </div>
          <div class="info-row">
            <span>{{ t('order.status') }}:</span>
            <span :class="['admin-badge', 'admin-badge-' + getStatusClass(selectedOrder.status)]">{{ selectedOrder.status }}</span>
          </div>
          <div class="info-row">
            <span>{{ t('order.created_at') }}:</span>
            <span>{{ formatDate(selectedOrder.created_at) }}</span>
          </div>
          <div v-if="selectedOrder.paid_at" class="info-row">
            <span>{{ t('order.paid_at') }}:</span>
            <span>{{ formatDate(selectedOrder.paid_at) }}</span>
          </div>
        </div>
        
        <div class="status-actions">
          <h4>{{ t('admin.update_status') }}</h4>
          <div class="buttons">
            <button 
              v-if="canUpdateStatus(selectedOrder, 'PROCESSING')"
              @click="updateStatus(selectedOrder!.order_id, 'PROCESSING')"
              class="admin-btn admin-btn-info"
            >
              Processing
            </button>
            <button 
              v-if="canUpdateStatus(selectedOrder, 'READY')"
              @click="updateStatus(selectedOrder!.order_id, 'READY')"
              class="admin-btn admin-btn-warning"
            >
              Ready
            </button>
            <button 
              v-if="canUpdateStatus(selectedOrder, 'COMPLETED')"
              @click="updateStatus(selectedOrder!.order_id, 'COMPLETED')"
              class="admin-btn admin-btn-success"
            >
              Completed
            </button>
            <button 
              v-if="canUpdateStatus(selectedOrder, 'CANCELLED')"
              @click="updateStatus(selectedOrder!.order_id, 'CANCELLED')"
              class="admin-btn admin-btn-danger"
            >
              Cancel
            </button>
          </div>
        </div>
        
        <div class="admin-modal-actions">
          <button @click="selectedOrder = null" class="admin-btn admin-btn-secondary">{{ t('common.close') }}</button>
        </div>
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

.date-range {
  display: flex;
  align-items: center;
  gap: 8px;
}

.date-range span {
  color: #999;
}

.table-responsive {
  overflow-x: auto;
}

.order-no {
  font-family: 'SF Mono', Monaco, monospace;
  font-weight: 600;
  color: #ff6b35;
}

.customer-info {
  display: flex;
  flex-direction: column;
}

.customer-name {
  font-weight: 500;
  color: #333;
}

.customer-phone {
  font-size: 12px;
  color: #999;
}

.amount {
  font-weight: 600;
  color: #4caf50;
}

.date {
  font-size: 13px;
  color: #666;
}

.btn-sm {
  padding: 6px 12px;
  font-size: 12px;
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

.order-info {
  background: #f8f8f8;
  padding: 16px;
  border-radius: 8px;
  margin-bottom: 20px;
}

.info-row {
  display: flex;
  justify-content: space-between;
  padding: 8px 0;
  border-bottom: 1px solid #eee;
}

.info-row:last-child {
  border-bottom: none;
}

.info-row span:first-child {
  color: #666;
}

.info-row .highlight {
  font-weight: 600;
  color: #4caf50;
  font-size: 16px;
}

.status-actions {
  margin-bottom: 20px;
}

.status-actions h4 {
  margin: 0 0 12px;
  font-size: 14px;
  color: #666;
}

.buttons {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

@media (max-width: 768px) {
  .filter-row {
    flex-direction: column;
    align-items: stretch;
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