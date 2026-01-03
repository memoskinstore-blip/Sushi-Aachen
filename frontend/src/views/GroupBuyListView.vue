<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { groupBuyService, type GroupBuyItem, type GroupBuyStats } from '../services/groupBuy'

const { t } = useI18n()
const router = useRouter()

const groupBuyItems = ref<GroupBuyItem[]>([])
const stats = ref<GroupBuyStats | null>(null)
const loading = ref(false)
const error = ref('')

async function fetchGroupBuyStats() {
  try {
    const response = await groupBuyService.getStats()
    stats.value = response.data
  } catch (e) {
    console.error('Failed to fetch stats:', e)
  }
}

async function fetchGroupBuyItems() {
  loading.value = true
  error.value = ''

  try {
    const response = await groupBuyService.getMy()
    groupBuyItems.value = response.data.map((item: any) => ({
      id: item.id,
      share_code: item.share_code,
      product_name: item.product_name,
      product_image: item.product_image,
      group_price: item.group_price,
      required_participants: item.required_participants,
      current_participants: item.current_participants,
      progress: item.current_participants / item.required_participants,
      status: item.status,
      expires_at: item.expires_at
    }))
  } catch (e: any) {
    console.error('Failed to fetch group buy items:', e)
    error.value = e.response?.data?.message || 'Failed to load group buy items'
  } finally {
    loading.value = false
  }
}

function joinGroup(code: string) {
  router.push(`/group/join/${code}`)
}

const formatPrice = (price: number): string => {
  return price.toFixed(2).replace('.', ',')
}

onMounted(() => {
  fetchGroupBuyStats()
  fetchGroupBuyItems()
})
</script>

<template>
  <div class="group-buy-page">
    <!-- 品牌头 -->
    <div class="club-branding">
      <h1 class="club-title">GOLD SUSHI CLUB</h1>
      <div class="club-crown">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
          <path d="M5 16L3 5L8.5 10L12 4L15.5 10L21 5L19 16H5M19 19C19 19.6 18.6 20 18 20H6C5.4 20 5 19.6 5 19V18H19V19Z" />
        </svg>
      </div>
      <p class="exclusive-membership">EXCLUSIVE MEMBER</p>
    </div>

    <!-- 统计横幅 -->
    <div v-if="stats" class="stats-banner">
      <div class="stat-item">
        <span class="stat-num">{{ stats.active_groups || 0 }}</span>
        <span class="stat-label">ACTIVE</span>
      </div>
      <div class="stat-item">
        <span class="stat-num">{{ stats.total_participants || 0 }}</span>
        <span class="stat-label">PARTICIPANTS</span>
      </div>
      <div class="stat-item">
        <span class="stat-num">{{ stats.completed_groups || 0 }}</span>
        <span class="stat-label">COMPLETED</span>
      </div>
    </div>

    <!-- 错误提示 -->
    <div v-if="error" class="error-message">{{ error }}</div>
    <div v-if="loading && groupBuyItems.length === 0" class="loading">Loading group buys...</div>

    <!-- 团购列表 -->
    <div v-if="!loading || groupBuyItems.length > 0" class="club-list">
      <div v-for="item in groupBuyItems" :key="item.id" class="club-card" @click="joinGroup(item.share_code)">
        <div class="club-card-progress">
          <div class="gold-progress">
            <div class="fill" :style="{ width: `${Math.min(100, (item.current_participants / item.required_participants) * 100)}%` }"></div>
          </div>
          <span class="claim-text">GROUP BUY: {{ Math.round((item.current_participants / item.required_participants) * 100) }}% CLAIMED</span>
        </div>
        
        <div class="club-card-body">
          <div class="club-card-info">
            <h4>{{ item.product_name }}</h4>
            <div class="club-price">€{{ formatPrice(item.group_price) }}</div>
          </div>
          <button class="club-join-btn">JOIN NOW</button>
        </div>
      </div>

      <!-- 空状态 -->
      <div v-if="groupBuyItems.length === 0 && !loading" class="empty-state">
        <p>No active group buys yet.</p>
        <button class="create-btn" @click="router.push('/create-group')">Start a Group Buy</button>
      </div>
    </div>

    <!-- 底部占位 -->
    <div class="bottom-spacer"></div>
  </div>
</template>

<style scoped>
.group-buy-page {
  min-height: 100vh;
  background-color: #050505;
  color: var(--color-white);
  padding-bottom: 90px;
  font-family: 'Inter', sans-serif;
}

/* ========== 团购 Club 品牌 ========== */
.club-branding {
  text-align: center;
  padding: 30px 0 10px;
}

.club-title {
  font-family: 'Playfair Display', serif;
  font-size: 24px;
  letter-spacing: 0.1em;
  color: var(--color-gold);
  margin-bottom: 8px;
}

.club-crown {
  color: var(--color-gold);
  margin-bottom: 10px;
}

.exclusive-membership {
  font-size: 10px;
  letter-spacing: 0.2em;
  color: #666;
}

/* ========== 统计横幅 ========== */
.stats-banner {
  display: flex;
  justify-content: center;
  gap: 40px;
  padding: 20px;
  background: #0a0a0a;
  margin: 0 20px;
  border-radius: 16px;
  border: 1px solid #1a1a1a;
}

.stat-item {
  text-align: center;
}

.stat-num {
  display: block;
  font-family: 'Playfair Display', serif;
  font-size: 28px;
  color: var(--color-gold);
  margin-bottom: 4px;
}

.stat-label {
  font-size: 10px;
  color: #666;
  letter-spacing: 0.1em;
}

/* ========== 错误和加载状态 ========== */
.error-message {
  background: rgba(255, 77, 77, 0.1);
  border: 1px solid #ff4d4d;
  color: #ff4d4d;
  padding: 16px;
  border-radius: 12px;
  margin: 20px;
  text-align: center;
}

.loading {
  text-align: center;
  color: #666;
  padding: 40px;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: #666;
}

.create-btn {
  background: var(--gradient-gold);
  border: none;
  border-radius: 25px;
  padding: 14px 32px;
  color: #000;
  font-weight: 800;
  font-size: 12px;
  letter-spacing: 0.1em;
  cursor: pointer;
  margin-top: 20px;
}

/* ========== 团购列表 ========== */
.club-list {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.club-card {
  background: #0a0a0a;
  border-radius: 20px;
  padding: 24px;
  border: 1px solid #1a1a1a;
  transition: all 0.3s ease;
  cursor: pointer;
}

.club-card:hover {
  border-color: rgba(212, 175, 55, 0.3);
  transform: translateY(-2px);
}

.club-card-progress {
  margin-bottom: 20px;
}

.gold-progress {
  height: 4px;
  background: #222;
  border-radius: 2px;
  overflow: hidden;
}

.gold-progress .fill {
  height: 100%;
  background: var(--gradient-gold);
}

.claim-text {
  font-size: 10px;
  letter-spacing: 0.05em;
  color: var(--color-gold);
  margin-top: 8px;
  display: block;
}

.club-card-body {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.club-card-info h4 {
  font-size: 18px;
  color: #fff;
  margin-bottom: 4px;
  font-family: 'Playfair Display', serif;
}

.club-price {
  font-size: 16px;
  font-weight: 600;
  color: var(--color-gold);
}

.club-join-btn {
  background: rgba(212,175,55,0.1);
  border: 1px solid var(--color-gold);
  color: var(--color-gold);
  padding: 10px 24px;
  border-radius: 25px;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.3s ease;
}

.club-join-btn:hover {
  background: var(--gradient-gold);
  color: #000;
}

.bottom-spacer {
  height: 100px;
}

/* ========== 响应式调整 ========== */
@media (max-width: 400px) {
  .stats-banner {
    gap: 20px;
    padding: 16px;
  }
  
  .stat-num {
    font-size: 22px;
  }
  
  .club-card-info h4 {
    font-size: 16px;
  }
}
</style>