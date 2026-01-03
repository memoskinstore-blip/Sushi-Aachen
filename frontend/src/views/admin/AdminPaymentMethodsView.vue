<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '../../services/api'

const { t, locale } = useI18n()

interface PaymentMethod {
  id: number
  payment_type: string
  name: Record<string, string>
  description?: Record<string, string> | undefined
  icon?: string | undefined
  display_order: number
  is_enabled: boolean
}

const paymentMethods = ref<PaymentMethod[]>([])
const loading = ref(true)
const showModal = ref(false)
const editingMethod = ref<PaymentMethod | null>(null)
const form = ref({
  payment_type: '',
  name_zh: '',
  name_de: '',
  name_en: '',
  description_zh: '',
  description_de: '',
  description_en: '',
  icon: '',
  display_order: 0,
  is_enabled: true
})

const availableIcons = [
  { value: 'paypal', label: 'PayPal', icon: '💳' },
  { value: 'cash', label: 'Cash', icon: '💵' },
  { value: 'credit-card', label: 'Credit Card', icon: '💳' },
  { value: 'wechat', label: 'WeChat', icon: '📱' },
  { value: 'alipay', label: 'Alipay', icon: '📱' },
  { value: 'bank', label: 'Bank Transfer', icon: '🏦' }
]

async function fetchPaymentMethods() {
  loading.value = true
  try {
    const response = await api.get('/api/admin/payment-methods')
    if (response.data && response.data.payment_methods) {
      paymentMethods.value = response.data.payment_methods as PaymentMethod[]
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function openCreateModal() {
  editingMethod.value = null
  form.value = {
    payment_type: '',
    name_zh: '',
    name_de: '',
    name_en: '',
    description_zh: '',
    description_de: '',
    description_en: '',
    icon: 'paypal',
    display_order: paymentMethods.value.length + 1,
    is_enabled: true
  }
  showModal.value = true
}

function openEditModal(method: PaymentMethod) {
  editingMethod.value = method
  form.value = {
    payment_type: method.payment_type,
    name_zh: method.name.zh || '',
    name_de: method.name.de || '',
    name_en: method.name.en || '',
    description_zh: method.description?.zh || '',
    description_de: method.description?.de || '',
    description_en: method.description?.en || '',
    icon: method.icon || 'paypal',
    display_order: method.display_order,
    is_enabled: method.is_enabled
  }
  showModal.value = true
}

async function saveMethod() {
  const name = {
    zh: form.value.name_zh,
    de: form.value.name_de,
    en: form.value.name_en
  }
  const description = {
    zh: form.value.description_zh,
    de: form.value.description_de,
    en: form.value.description_en
  }

  const payload = {
    payment_type: form.value.payment_type,
    name,
    description: Object.keys(description).some(k => description[k as keyof typeof description]) ? description : undefined,
    icon: form.value.icon,
    display_order: form.value.display_order,
    is_enabled: form.value.is_enabled
  }

  const url = editingMethod.value
    ? `/api/admin/payment-methods/${editingMethod.value.id}`
    : '/api/admin/payment-methods'
  const method = editingMethod.value ? 'put' : 'post'

  try {
    const response = await api[method](url, payload)

    if (response.status === 200 || response.status === 201) {
      showModal.value = false
      fetchPaymentMethods()
    } else {
      const data = response.data
      alert(data.message || t('common.error'))
    }
  } catch (e: any) {
    console.error(e)
    alert(e.response?.data?.message || t('common.error'))
  }
}

async function toggleMethod(method: PaymentMethod) {
  try {
    await api.patch(`/api/admin/payment-methods/${method.id}/toggle`)
    fetchPaymentMethods()
  } catch (e) {
    console.error(e)
  }
}

async function deleteMethod(id: number) {
  if (!confirm(t('admin.confirm_delete'))) return

  try {
    await api.delete(`/api/admin/payment-methods/${id}`)
    fetchPaymentMethods()
  } catch (e: any) {
    console.error(e)
    alert(e.response?.data?.message || t('common.error'))
  }
}

async function moveUp(index: number) {
  if (index === 0 || !paymentMethods.value[index - 1]) return
  const newOrder = [...paymentMethods.value]
  const temp = newOrder[index - 1]!
  newOrder[index - 1] = newOrder[index]!
  newOrder[index] = temp
  await updateOrder(newOrder)
}

async function moveDown(index: number) {
  if (index >= paymentMethods.value.length - 1 || !paymentMethods.value[index + 1]) return
  const newOrder = [...paymentMethods.value]
  const temp = newOrder[index]!
  newOrder[index] = newOrder[index + 1]!
  newOrder[index + 1] = temp
  await updateOrder(newOrder)
}

async function updateOrder(methods: PaymentMethod[]) {
  const ids = methods.map(m => m.id)
  try {
    await api.put('/api/admin/payment-methods/reorder', { ids })
    fetchPaymentMethods()
  } catch (e) {
    console.error(e)
  }
}

function getLocalizedName(method: PaymentMethod) {
  const lang = locale.value as keyof typeof method.name
  return method.name[lang] || method.name.de || method.name.en || method.payment_type
}

function getIcon(icon?: string) {
  const found = availableIcons.find(i => i.value === icon)
  return found?.icon || '💳'
}

function handleLogout() {
  localStorage.removeItem('admin_token')
  localStorage.removeItem('admin_user')
  window.location.href = '/admin/login'
}

onMounted(fetchPaymentMethods)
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
          <h2>{{ t('nav.payment_methods') }}</h2>
          <button @click="openCreateModal" class="admin-btn admin-btn-primary">{{ t('admin.add_payment_method') }}</button>
        </div>

        <div v-if="loading" class="admin-loading">{{ t('common.loading') }}</div>

        <div v-else class="payment-methods-table">
          <table>
            <thead>
              <tr>
                <th>{{ t('payment.order') }}</th>
                <th>{{ t('payment.icon') }}</th>
                <th>{{ t('payment.type') }}</th>
                <th>{{ t('payment.name') }}</th>
                <th>{{ t('payment.status') }}</th>
                <th>{{ t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(method, index) in paymentMethods" :key="method.id">
                <td class="order-cell">
                  <button @click="moveUp(index)" :disabled="index === 0" class="order-btn">↑</button>
                  <button @click="moveDown(index)" :disabled="index === paymentMethods.length - 1" class="order-btn">↓</button>
                  <span class="order-number">{{ method.display_order }}</span>
                </td>
                <td class="icon-cell">{{ getIcon(method.icon) }}</td>
                <td class="type-cell">
                  <code>{{ method.payment_type }}</code>
                </td>
                <td class="name-cell">{{ getLocalizedName(method) }}</td>
                <td>
                  <span :class="['admin-badge', method.is_enabled ? 'admin-badge-success' : 'admin-badge-error']">
                    {{ method.is_enabled ? t('payment.enabled') : t('payment.disabled') }}
                  </span>
                </td>
                <td class="actions-cell">
                  <button @click="openEditModal(method)" class="admin-btn admin-btn-secondary">{{ t('common.edit') }}</button>
                  <button @click="toggleMethod(method)" class="admin-btn admin-btn-secondary">
                    {{ method.is_enabled ? t('payment.disable') : t('payment.enable') }}
                  </button>
                  <button @click="deleteMethod(method.id)" class="admin-btn admin-btn-danger">{{ t('common.delete') }}</button>
                </td>
              </tr>
            </tbody>
          </table>

          <div v-if="paymentMethods.length === 0" class="admin-empty">
            <div class="admin-empty-icon">💳</div>
            <p>{{ t('admin.no_payment_methods') }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="admin-modal-overlay" @click.self="showModal = false">
      <div class="admin-modal">
        <div class="admin-modal-header">
          <h3>{{ editingMethod ? t('admin.edit_payment_method') : t('admin.add_payment_method') }}</h3>
          <button class="admin-modal-close" @click="showModal = false">&times;</button>
        </div>

        <form @submit.prevent="saveMethod">
          <div class="admin-form-group">
            <label class="admin-label">{{ t('payment.type') }} (ID)</label>
            <input v-model="form.payment_type" class="admin-input" required :disabled="!!editingMethod" placeholder="e.g., paypal, cash" />
          </div>

          <div class="form-section">
            <h4>{{ t('payment.name') }}</h4>
            <div class="form-row">
              <div class="admin-form-group">
                <label class="admin-label">中文</label>
                <input v-model="form.name_zh" class="admin-input" required />
              </div>
              <div class="admin-form-group">
                <label class="admin-label">Deutsch</label>
                <input v-model="form.name_de" class="admin-input" required />
              </div>
              <div class="admin-form-group">
                <label class="admin-label">English</label>
                <input v-model="form.name_en" class="admin-input" required />
              </div>
            </div>
          </div>

          <div class="form-section">
            <h4>{{ t('payment.description') }}</h4>
            <div class="form-row">
              <div class="admin-form-group">
                <label class="admin-label">中文</label>
                <input v-model="form.description_zh" class="admin-input" />
              </div>
              <div class="admin-form-group">
                <label class="admin-label">Deutsch</label>
                <input v-model="form.description_de" class="admin-input" />
              </div>
              <div class="admin-form-group">
                <label class="admin-label">English</label>
                <input v-model="form.description_en" class="admin-input" />
              </div>
            </div>
          </div>

          <div class="form-row">
            <div class="admin-form-group">
              <label class="admin-label">{{ t('payment.icon') }}</label>
              <select v-model="form.icon" class="admin-select">
                <option v-for="icon in availableIcons" :key="icon.value" :value="icon.value">
                  {{ icon.icon }} {{ icon.label }}
                </option>
              </select>
            </div>
            <div class="admin-form-group">
              <label class="admin-label">{{ t('payment.order') }}</label>
              <input v-model.number="form.display_order" type="number" class="admin-input" />
            </div>
          </div>

          <div class="admin-form-group">
            <label class="admin-checkbox">
              <input v-model="form.is_enabled" type="checkbox" />
              <span>{{ t('payment.enabled') }}</span>
            </label>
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
.payment-methods-table {
  overflow-x: auto;
}

.payment-methods-table table {
  width: 100%;
  border-collapse: collapse;
}

.payment-methods-table th,
.payment-methods-table td {
  padding: 12px;
  text-align: left;
  border-bottom: 1px solid #eee;
}

.payment-methods-table th {
  background: #f5f5f5;
  font-weight: 600;
}

.order-cell {
  display: flex;
  align-items: center;
  gap: 4px;
}

.order-btn {
  padding: 4px 8px;
  border: 1px solid #ddd;
  background: white;
  border-radius: 4px;
  cursor: pointer;
}

.order-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.order-number {
  margin-left: 8px;
  font-weight: bold;
}

.icon-cell {
  font-size: 24px;
}

.type-cell code {
  background: #f0f0f0;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
}

.name-cell {
  max-width: 200px;
}

.actions-cell {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.actions-cell .admin-btn {
  padding: 6px 12px;
  font-size: 12px;
}

.form-section {
  margin-bottom: 20px;
  padding: 16px;
  background: #f8f8f8;
  border-radius: 8px;
}

.form-section h4 {
  margin: 0 0 12px;
  font-size: 14px;
  color: #666;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 12px;
}

.admin-checkbox {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}

.admin-checkbox input {
  width: 18px;
  height: 18px;
}
</style>
