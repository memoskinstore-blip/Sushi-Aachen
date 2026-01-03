<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { groupBuyService } from '../services/groupBuy'

const { t } = useI18n()
const router = useRouter()

const title = ref('')
const description = ref('')
const maxParticipants = ref(6)
const endDate = ref('')
const selectedProduct = ref<number | null>(null)
const items = ref([
  { name: '', quantity: 1, price: 0 }
])
const loading = ref(false)
const error = ref('')

const totalPrice = computed(() => {
  return items.value.reduce((sum, item) => sum + (item.price * item.quantity), 0)
})

function addItem() {
  items.value.push({ name: '', quantity: 1, price: 0 })
}

function removeItem(index: number) {
  items.value.splice(index, 1)
}

async function createGroupBuy() {
  if (!title.value || items.value.length === 0) {
    error.value = 'Please fill in all required fields'
    return
  }

  loading.value = true
  error.value = ''

  try {
    // Calculate duration in minutes from endDate
    const endTime = new Date(endDate.value)
    const now = new Date()
    const durationMinutes = Math.max(30, Math.round((endTime.getTime() - now.getTime()) / 60000))

    await groupBuyService.create({
      product_id: selectedProduct.value || 1,
      target_quantity: maxParticipants.value,
      price: totalPrice.value,
      duration_minutes: durationMinutes
    })

    router.push('/group')
  } catch (e: any) {
    console.error('Failed to create group buy:', e)
    error.value = e.response?.data?.message || 'Failed to create group buy. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="create-page">
    <div class="page-header">
      <h1 class="premium-title">{{ t('app.cta_title') }}</h1>
      <p class="premium-subtitle">{{ t('app.cta_desc') }}</p>
    </div>

    <form @submit.prevent="createGroupBuy" class="create-form-premium">
      <!-- 基础信息 -->
      <div class="form-section-premium">
        <h3 class="section-title">CORE DETAILS</h3>
        
        <div class="f-group">
          <label>SESSION TITLE</label>
          <input v-model="title" type="text" class="premium-input" placeholder="e.g. Friday Sushi Party" required />
        </div>
        
        <div class="f-group">
          <label>DESCRIPTION</label>
          <textarea v-model="description" class="premium-input" rows="3" placeholder="Describe your exclusive offer..."></textarea>
        </div>
        
        <div class="f-row">
          <div class="f-group">
            <label>CAPACITY (PERSONS)</label>
            <div class="select-wrapper">
              <select v-model="maxParticipants" class="premium-input">
                <option :value="4">4 PAX</option>
                <option :value="6">6 PAX</option>
                <option :value="8">8 PAX</option>
                <option :value="10">10 PAX</option>
              </select>
            </div>
          </div>
          <div class="f-group">
            <label>EXPIRY DATE/TIME</label>
            <input v-model="endDate" type="datetime-local" class="premium-input" required />
          </div>
        </div>
      </div>

      <!-- 菜单项 -->
      <div class="form-section-premium">
        <div class="section-header">
          <h3 class="section-title">CURATED MENU</h3>
          <button type="button" class="gold-add-btn" @click="addItem">+ ADD ITEM</button>
        </div>
        
        <div class="items-grid-premium">
          <div v-for="(item, index) in items" :key="index" class="item-entry-premium">
            <div class="entry-main">
              <input v-model="item.name" type="text" class="premium-input" placeholder="Item Name" required />
              <div class="entry-subs">
                <div class="sub-field">
                  <label>QTY</label>
                  <input v-model.number="item.quantity" type="number" class="premium-input" min="1" required />
                </div>
                <div class="sub-field">
                  <label>PRICE (€)</label>
                  <input v-model.number="item.price" type="number" class="premium-input" step="0.01" required />
                </div>
                <button v-if="items.length > 1" type="button" class="trash-btn" @click="removeItem(index)">
                  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M3 6h18M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="form-actions-premium">
        <button type="button" class="ghost-cancel-btn" @click="router.back()">{{ t('common.cancel') }}</button>
        <button type="submit" class="gold-submit-btn" :disabled="loading">
          <span v-if="loading" class="spinner"></span>
          <span v-else>{{ t('app.start_groupbuy') }}</span>
        </button>
      </div>
    </form>
  </div>
</template>

<style scoped>
.create-page {
  background-color: #050505;
  min-height: 100vh;
  padding: 60px 20px 120px;
  color: #fff;
  font-family: 'Inter', sans-serif;
}

.page-header {
  text-align: center;
  margin-bottom: 50px;
}

.premium-title {
  font-family: 'Playfair Display', serif;
  font-size: 32px;
  color: var(--color-gold);
  margin-bottom: 8px;
  letter-spacing: 0.1em;
}

.premium-subtitle {
  font-size: 13px;
  color: #444;
  letter-spacing: 0.2em;
  text-transform: uppercase;
}

.create-form-premium {
  max-width: 700px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 32px;
}

/* ========== Section ========== */
.form-section-premium {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 24px;
  padding: 32px;
}

.section-title {
  font-size: 11px;
  color: #444;
  letter-spacing: 0.2em;
  margin-bottom: 24px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.03);
  padding-bottom: 12px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 24px;
}

.section-header .section-title { border-bottom: none; margin-bottom: 0; padding-bottom: 0; }

.gold-add-btn {
  background: none;
  border: 1px solid var(--color-gold);
  color: var(--color-gold);
  padding: 6px 12px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 700;
  cursor: pointer;
}

/* ========== Inputs ========== */
.f-group { display: flex; flex-direction: column; gap: 8px; margin-bottom: 20px; }
.f-group label { font-size: 10px; color: #666; letter-spacing: 0.1em; }

.premium-input {
  width: 100%;
  background: #050505;
  border: 1px solid #1a1a1a;
  border-radius: 12px;
  padding: 16px;
  color: #fff;
  font-size: 14px;
  transition: all 0.3s ease;
}

.premium-input:focus { outline: none; border-color: var(--color-gold); }

.f-row { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; }

textarea.premium-input { resize: vertical; min-height: 100px; }

/* ========== Items Grid ========== */
.items-grid-premium { display: flex; flex-direction: column; gap: 16px; }

.item-entry-premium {
  background: #070707;
  border: 1px solid #111;
  border-radius: 16px;
  padding: 16px;
}

.entry-main { display: flex; flex-direction: column; gap: 16px; }

.entry-subs { display: flex; gap: 12px; align-items: flex-end; }
.sub-field { flex: 1; display: flex; flex-direction: column; gap: 4px; }
.sub-field label { font-size: 9px; color: #444; }

.trash-btn {
  background: none;
  border: none;
  color: #333;
  padding: 12px;
  cursor: pointer;
  transition: color 0.3s ease;
}
.trash-btn:hover { color: #ff4d4d; }

/* ========== Actions ========== */
.form-actions-premium {
  display: flex;
  justify-content: flex-end;
  gap: 20px;
  margin-top: 20px;
}

.ghost-cancel-btn {
  background: none;
  border: none;
  color: #444;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  padding: 18px 30px;
}

.gold-submit-btn {
  background: var(--gradient-gold);
  border: none;
  border-radius: 30px;
  padding: 18px 48px;
  color: #000;
  font-weight: 800;
  font-size: 14px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  cursor: pointer;
  transition: all 0.3s ease;
}

.gold-submit-btn:active { transform: scale(0.98); }
.gold-submit-btn:disabled { opacity: 0.5; cursor: not-allowed; }

@media (max-width: 480px) {
  .f-row { grid-template-columns: 1fr; }
  .form-actions-premium { flex-direction: column-reverse; }
  .gold-submit-btn { width: 100%; }
}
</style>
