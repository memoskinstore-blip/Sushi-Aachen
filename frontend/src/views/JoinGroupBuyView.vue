<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import { groupBuyService, type GroupBuyDetail } from '../services/groupBuy'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()

const groupBuy = ref<GroupBuyDetail | null>(null)
const loading = ref(false)
const error = ref('')
const userName = ref('')
const userPhone = ref('')
const shareCode = route.params.code as string

async function fetchGroupBuy() {
  try {
    const response = await groupBuyService.get(shareCode)
    const data = response.data
    groupBuy.value = {
      ...data,
      participants: data.participants || []
    }
  } catch (e: any) {
    console.error('Failed to load group buy:', e)
    error.value = e.response?.data?.message || 'Failed to load group buy'
  }
}

async function joinGroupBuy() {
  if (!groupBuy.value || !userName.value) {
    error.value = 'Please enter your name'
    return
  }

  loading.value = true
  error.value = ''

  try {
    await groupBuyService.join(shareCode, {
      product_id: groupBuy.value.id,
      quantity: 1,
      payment_method: 'paypal'
    })

    router.push('/order-success')
  } catch (e: any) {
    console.error('Failed to join group buy:', e)
    error.value = e.response?.data?.message || 'Failed to join group buy. Please try again.'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchGroupBuy()
})
</script>

<template>
  <div class="join-page">
    <div class="page-header">
      <h1 class="premium-title">{{ t('app.join_groupbuy') }}</h1>
    </div>

    <div v-if="error" class="error-message">{{ error }}</div>
    <div v-if="!groupBuy && !error" class="loading">Loading...</div>

    <div v-else class="join-container">
      <!-- 团购核心卡片 -->
      <div class="premium-detail-card">
        <div class="card-header">
          <div class="status-box">
            <span class="dot-pulse"></span>
            <span class="status-txt">LIVE SESSION</span>
          </div>
          <span class="host">HOSTED BY: {{ groupBuy?.initiator_name || 'Unknown' }}</span>
        </div>

        <h2 class="g-title">{{ groupBuy?.product_name || 'Group Buy' }}</h2>
        <p class="g-desc">{{ groupBuy?.product_name_en || '' }}</p>

        <div class="g-pricing">
          <div class="p-main">
            <span class="cur">€</span>
            <span class="num">{{ (groupBuy?.group_price || 0).toFixed(2) }}</span>
          </div>
          <span class="p-orig">WAS €{{ (groupBuy?.original_price || 0).toFixed(2) }}</span>
        </div>

        <div class="g-members">
          <div class="m-head">
            <label>MEMBERS JOINED</label>
            <span class="count">{{ groupBuy?.current_participants || 0 }} / {{ groupBuy?.required_participants || 0 }}</span>
          </div>
          <div class="avatar-stack">
            <div v-for="(p, i) in (groupBuy?.participants || []).slice(0, 4)" :key="i" class="av-unit">
              {{ p.name?.charAt(0) || '?' }}
            </div>
            <div v-for="i in Math.max(0, 4 - (groupBuy?.participants?.length || 0))" :key="`empty-${i}`" class="av-unit empty">?</div>
          </div>
        </div>

        <div class="g-timer">
          <div class="timer-inner">
            <span class="t-label">EXPIRES</span>
            <span class="t-val">{{ groupBuy?.expires_at ? new Date(groupBuy.expires_at).toLocaleString() : 'N/A' }}</span>
          </div>
        </div>
      </div>

      <!-- 参与表单 -->
      <div class="premium-form-card">
        <h3 class="f-title">RESERVE YOUR SPOT</h3>
        
        <div class="f-inputs">
          <div class="f-field">
            <label>{{ t('auth.name') }}</label>
            <input v-model="userName" type="text" class="premium-input" placeholder="Full Name" required />
          </div>
          
          <div class="f-field">
            <label>{{ t('auth.phone') }}</label>
            <input v-model="userPhone" type="tel" class="premium-input" placeholder="+49 000 0000000" />
          </div>
        </div>

        <button class="gold-submit-btn" @click="joinGroupBuy" :disabled="loading">
          <span v-if="loading" class="spinner"></span>
          <span v-else>CONFIRM JOIN • €{{ (groupBuy?.group_price || 0).toFixed(2) }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.join-page {
  background-color: #050505;
  min-height: 100vh;
  padding: 60px 20px 120px;
  color: #fff;
  font-family: 'Inter', sans-serif;
}

.page-header {
  text-align: center;
  margin-bottom: 40px;
}

.premium-title {
  font-family: 'Playfair Display', serif;
  font-size: 28px;
  color: var(--color-gold);
  letter-spacing: 0.1em;
}

.error-message {
  background: rgba(255, 77, 77, 0.1);
  border: 1px solid #ff4d4d;
  color: #ff4d4d;
  padding: 16px;
  border-radius: 12px;
  margin: 20px auto;
  max-width: 500px;
  text-align: center;
}

.loading {
  text-align: center;
  color: #666;
  padding: 40px;
}

.join-container {
  max-width: 500px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 32px;
}

/* ========== 详情卡片 ========== */
.premium-detail-card {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 24px;
  padding: 30px;
  position: relative;
  overflow: hidden;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.status-box {
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(212, 175, 55, 0.05);
  padding: 4px 10px;
  border-radius: 4px;
}

.dot-pulse {
  width: 6px;
  height: 6px;
  background: var(--color-gold);
  border-radius: 50%;
  box-shadow: 0 0 10px var(--color-gold);
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0% { transform: scale(1); opacity: 1; }
  50% { transform: scale(1.5); opacity: 0.5; }
  100% { transform: scale(1); opacity: 1; }
}

.status-txt { font-size: 10px; font-weight: 700; color: var(--color-gold); letter-spacing: 0.1em; }
.host { font-size: 10px; color: #444; text-transform: uppercase; letter-spacing: 0.05em; }

.g-title { font-family: 'Playfair Display', serif; font-size: 24px; margin-bottom: 12px; }
.g-desc { font-size: 14px; color: #666; line-height: 1.6; margin-bottom: 30px; }

.g-pricing {
  display: flex;
  align-items: baseline;
  gap: 16px;
  margin-bottom: 30px;
}

.p-main { color: var(--color-gold); }
.p-main .cur { font-size: 18px; margin-right: 4px; }
.p-main .num { font-family: 'Playfair Display', serif; font-size: 36px; font-weight: 700; }
.p-orig { font-size: 14px; color: #333; text-decoration: line-through; }

.g-members { margin-bottom: 30px; }
.m-head { display: flex; justify-content: space-between; margin-bottom: 12px; }
.m-head label { font-size: 10px; color: #444; letter-spacing: 0.1em; }
.m-head .count { font-size: 12px; font-weight: 700; color: var(--color-gold); }

.avatar-stack { display: flex; gap: 8px; }
.av-unit {
  width: 36px;
  height: 36px;
  background: var(--gradient-gold);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #000;
  font-size: 12px;
  font-weight: 800;
}
.av-unit.empty { background: #111; color: #333; border: 1px dashed #222; }

.g-menu { margin-bottom: 30px; }
.g-menu label { font-size: 10px; color: #444; letter-spacing: 0.1em; display: block; margin-bottom: 12px; }
.menu-list { display: flex; flex-direction: column; gap: 10px; }
.m-row { display: flex; justify-content: space-between; font-size: 14px; color: #888; }
.m-row small { color: var(--color-gold); margin-left: 4px; font-weight: 700; }
.m-row .p { color: #fff; font-weight: 600; }

.g-timer {
  background: #000;
  border: 1px solid #111;
  border-radius: 12px;
  padding: 16px;
}

.timer-inner { display: flex; justify-content: space-between; align-items: center; }
.t-label { font-size: 10px; color: #444; font-weight: 700; }
.t-val { font-size: 14px; color: #fff; font-weight: 400; }

/* ========== 表单卡片 ========== */
.premium-form-card {
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 24px;
  padding: 30px;
}

.f-title { font-size: 14px; letter-spacing: 0.2em; color: #444; margin-bottom: 24px; text-align: center; }
.f-inputs { display: flex; flex-direction: column; gap: 20px; margin-bottom: 32px; }

.f-field { display: flex; flex-direction: column; gap: 8px; }
.f-field label { font-size: 10px; color: #555; text-transform: uppercase; letter-spacing: 0.1em; }

.premium-input {
  background: #050505;
  border: 1px solid #1a1a1a;
  border-radius: 12px;
  padding: 14px 16px;
  color: #fff;
  font-size: 14px;
  transition: all 0.3s ease;
}

.premium-input:focus { outline: none; border-color: var(--color-gold); }

.gold-submit-btn {
  width: 100%;
  background: var(--gradient-gold);
  border: none;
  border-radius: 30px;
  padding: 18px;
  color: #000;
  font-weight: 800;
  font-size: 14px;
  letter-spacing: 0.15em;
  text-transform: uppercase;
  cursor: pointer;
  transition: all 0.3s ease;
}

.gold-submit-btn:active { transform: scale(0.98); }
.gold-submit-btn:disabled { opacity: 0.5; cursor: not-allowed; }
</style>
