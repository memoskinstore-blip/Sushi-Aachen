<script setup lang="ts">
import { onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useUserStore } from '../stores/user'

const { t } = useI18n()
const router = useRouter()
const userStore = useUserStore()

function handleLogout() {
  userStore.logout()
  router.push('/')
}

onMounted(() => {
  if (userStore.isLoggedIn) {
    userStore.fetchUser()
  }
})
</script>

<template>
  <div class="profile-page" v-if="userStore.user">
    <div class="profile-header">
      <div class="avatar-premium">
        {{ userStore.user.name.charAt(0) }}
      </div>
      <h1 class="user-name">{{ userStore.user.name }}</h1>
      <p class="user-email">{{ userStore.user.email }}</p>
      
      <div class="member-badge-premium">
        <div class="badge-content">
          <div class="tier-info">
            <span class="tier-label">{{ userStore.user.memberLevel || 'Basic' }} Member</span>
            <span class="tier-points">{{ userStore.user.points || 0 }} PTS</span>
          </div>
          <div class="tier-progress-container">
            <div class="p-bar">
              <div class="p-fill" style="width: 65%"></div>
            </div>
            <span class="p-hint">350 points to next level</span>
          </div>
        </div>
      </div>
    </div>

    <div class="profile-nav-sections">
      <!-- Account Info -->
      <div class="nav-group-premium">
        <h3 class="grp-title">{{ t('auth.profile') }}</h3>
        <div class="info-list-item">
          <span class="l">{{ t('auth.name') }}</span>
          <span class="v">{{ userStore.user.name }}</span>
        </div>
        <div class="info-list-item">
          <span class="l">{{ t('auth.phone') }}</span>
          <span class="v">{{ userStore.user.phone || '-' }}</span>
        </div>
      </div>

      <!-- Quick Actions -->
      <div class="nav-group-premium">
        <h3 class="grp-title">{{ t('nav.orders') }}</h3>
        <router-link to="/orders" class="p-nav-item">
          <span class="n">{{ t('nav.orders') }}</span>
          <svg class="chevron" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="9 18 15 12 9 6"></polyline>
          </svg>
        </router-link>
        <router-link to="/group" class="p-nav-item">
          <span class="n">{{ t('nav.groupbuy') }}</span>
          <svg class="chevron" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="9 18 15 12 9 6"></polyline>
          </svg>
        </router-link>
      </div>

      <!-- Support -->
      <div class="nav-group-premium">
        <h3 class="grp-title">{{ t('footer.about') }}</h3>
        <router-link to="/about" class="p-nav-item">
          <span class="n">{{ t('footer.about') }}</span>
          <svg class="chevron" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="9 18 15 12 9 6"></polyline>
          </svg>
        </router-link>
        <router-link to="/privacy" class="p-nav-item">
          <span class="n">{{ t('footer.privacy') }}</span>
          <svg class="chevron" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="9 18 15 12 9 6"></polyline>
          </svg>
        </router-link>
      </div>

      <button class="logout-action-btn" @click="handleLogout">
        {{ t('auth.logout') }}
      </button>
    </div>
  </div>
  <div v-else class="profile-loading-screen">
    <div class="spin-gold"></div>
  </div>
</template>

<style scoped>
.profile-page {
  background-color: #050505;
  min-height: 100vh;
  padding: 60px 20px 120px;
  color: #fff;
  font-family: 'Inter', sans-serif;
}

.profile-header {
  text-align: center;
  margin-bottom: 50px;
}

.avatar-premium {
  width: 90px;
  height: 90px;
  border-radius: 50%;
  background: #0a0a0a;
  border: 1px solid var(--color-gold);
  margin: 0 auto 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: 'Playfair Display', serif;
  font-size: 36px;
  color: var(--color-gold);
  box-shadow: 0 0 20px rgba(212, 175, 55, 0.1);
}

.user-name {
  font-family: 'Playfair Display', serif;
  font-size: 26px;
  margin-bottom: 4px;
}

.user-email {
  font-size: 13px;
  color: #666;
  margin-bottom: 32px;
}

/* ========== 会员卡片 ========== */
.member-badge-premium {
  background: linear-gradient(135deg, #111 0%, #050505 100%);
  border: 1px solid #1a1a1a;
  border-radius: 24px;
  padding: 24px;
  max-width: 400px;
  margin: 0 auto;
}

.tier-info {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 20px;
}

.tier-label {
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.15em;
  color: var(--color-gold);
  font-weight: 700;
}

.tier-points { font-family: 'Playfair Display', serif; font-size: 20px; color: #fff; }

.p-bar {
  height: 4px;
  background: #1a1a1a;
  border-radius: 2px;
  margin-bottom: 10px;
  overflow: hidden;
}

.p-fill {
  height: 100%;
  background: var(--gradient-gold);
  box-shadow: 0 0 10px var(--color-gold);
}

.p-hint { font-size: 10px; color: #444; letter-spacing: 0.05em; text-transform: uppercase; }

/* ========== 导航列表 ========== */
.profile-nav-sections {
  max-width: 500px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 32px;
}

.grp-title {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.15em;
  color: #444;
  margin-bottom: 16px;
  padding-left: 8px;
}

.info-list-item {
  display: flex;
  justify-content: space-between;
  padding: 16px 8px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.03);
  font-size: 14px;
}

.info-list-item .l { color: #666; }
.info-list-item .v { color: #fff; font-weight: 500; }

.p-nav-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 8px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.03);
  text-decoration: none;
  color: #888;
  transition: all 0.3s ease;
}

.p-nav-item:hover { color: #fff; border-bottom-color: var(--color-gold); }
.p-nav-item .chevron { color: #333; }
.p-nav-item:hover .chevron { color: var(--color-gold); }

/* ========== 退出按钮 ========== */
.logout-action-btn {
  background: none;
  border: 1px solid #1a1a1a;
  padding: 16px;
  border-radius: 30px;
  color: #888;
  font-size: 13px;
  font-weight: 600;
  margin-top: 20px;
  cursor: pointer;
}

.logout-action-btn:hover { border-color: #ff4d4d; color: #ff4d4d; }

/* ========== 加载中 ========== */
.profile-loading-screen {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #050505;
}

.spin-gold {
  width: 40px;
  height: 40px;
  border: 2px solid rgba(212, 175, 55, 0.1);
  border-top-color: var(--color-gold);
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin { to { transform: rotate(360deg); } }
</style>
