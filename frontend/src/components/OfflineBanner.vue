<template>
  <div v-if="showBanner" :class="['offline-banner', { offline: isOffline }]">
    <div class="banner-container">
      <div class="banner-icon">
        <svg v-if="isOffline" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M1 1l22 22"/>
          <path d="M16.72 11.06A10.94 10.94 0 0 1 19 12.55"/>
          <path d="M5 12.55a10.94 10.94 0 0 1 5.17-2.39"/>
          <path d="M10.71 5.05A16 16 0 0 1 22.58 9"/>
          <path d="M1.42 9a15.91 15.91 0 0 1 4.7-2.88"/>
          <path d="M8.53 16.11a6 6 0 0 1 6.95 0"/>
          <line x1="12" y1="20" x2="12.01" y2="20"/>
        </svg>
        <svg v-else width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M5 12.55a11 11 0 0 1 14.08 0"/>
          <path d="M1.42 9a16 16 0 0 1 21.16 0"/>
          <path d="M8.53 16.11a6 6 0 0 1 6.95 0"/>
          <line x1="12" y1="20" x2="12.01" y2="20"/>
        </svg>
      </div>
      <div class="banner-message">
        <div class="message-title">
          {{ isOffline ? t('pwa.offlineTitle') : t('pwa.onlineTitle') }}
        </div>
        <div class="message-description">
          {{ isOffline ? offlineMessage : onlineMessage }}
        </div>
      </div>
      <button v-if="isOffline" @click="handleRetry" class="btn-retry">
        {{ t('pwa.retryButton') }}
      </button>
      <button v-else @click="handleDismiss" class="btn-dismiss">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <line x1="18" y1="6" x2="6" y2="18"/>
          <line x1="6" y1="6" x2="18" y2="18"/>
        </svg>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

// State
const isOffline = ref(!navigator.onLine)
const showBanner = ref(false)
const cachedDataAvailable = ref(false)

// Computed
const offlineMessage = computed(() => {
  if (cachedDataAvailable.value) {
    return t('pwa.offlineWithCache')
  }
  return t('pwa.offlineWithoutCache')
})

const onlineMessage = computed(() => {
  return t('pwa.onlineMessage')
})

// Check if cached data is available
const checkCachedData = async () => {
  try {
    // Check if Service Worker has cached data
    if ('caches' in window) {
      const cacheNames = await caches.keys()
      cachedDataAvailable.value = cacheNames.length > 0
    }
  } catch (error) {
    console.error('Error checking caches:', error)
    cachedDataAvailable.value = false
  }
}

// Handle online event
const handleOnline = () => {
  isOffline.value = false
  showBanner.value = true

  // Auto-hide after 3 seconds
  setTimeout(() => {
    if (!isOffline.value) {
      showBanner.value = false
    }
  }, 3000)

  // Sync any pending data
  syncPendingData()
}

// Handle offline event
const handleOffline = () => {
  isOffline.value = true
  showBanner.value = true
  checkCachedData()
}

// Handle retry button click
const handleRetry = async () => {
  // Try to reconnect
  try {
    const response = await fetch(window.location.href, {
      method: 'HEAD',
      cache: 'no-store'
    })

    if (response.ok) {
      isOffline.value = false
      showBanner.value = false
      syncPendingData()
    }
  } catch (error) {
    console.error('Retry failed:', error)
  }
}

// Handle dismiss button click
const handleDismiss = () => {
  showBanner.value = false
}

// Sync pending data (cart, etc.)
const syncPendingData = async () => {
  try {
    // Dispatch event for cart store to sync
    window.dispatchEvent(new CustomEvent('online'))
  } catch (error) {
    console.error('Error syncing pending data:', error)
  }
}

// Lifecycle hooks
onMounted(() => {
  // Initial state
  isOffline.value = !navigator.onLine

  // Listen for online/offline events
  window.addEventListener('online', handleOnline)
  window.addEventListener('offline', handleOffline)

  // Check initial cached data
  checkCachedData()
})

onUnmounted(() => {
  window.removeEventListener('online', handleOnline)
  window.removeEventListener('offline', handleOffline)
})
</script>

<style scoped>
.offline-banner {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 9998;
  transition: all 0.3s ease;
}

.offline-banner.offline {
  background: linear-gradient(135deg, #8B4513 0%, #A0522D 100%);
  border-bottom: 2px solid #D4AF37;
}

.offline-banner:not(.offline) {
  background: linear-gradient(135deg, #228B22 0%, #32CD32 100%);
  border-bottom: 2px solid #90EE90;
}

.banner-container {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
}

.banner-icon {
  flex-shrink: 0;
  color: #F7F2E9;
}

.banner-message {
  flex: 1;
  min-width: 0;
}

.message-title {
  color: #F7F2E9;
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 2px;
}

.message-description {
  color: #F7F2E9;
  font-size: 14px;
  opacity: 0.9;
}

.btn-retry {
  flex-shrink: 0;
  background: #D4AF37;
  color: #050505;
  border: none;
  padding: 8px 16px;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
  white-space: nowrap;
}

.btn-retry:hover {
  background: #e5c349;
  transform: translateY(-1px);
}

.btn-retry:active {
  transform: translateY(0);
}

.btn-dismiss {
  flex-shrink: 0;
  background: transparent;
  border: none;
  color: #F7F2E9;
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
  transition: all 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
}

.btn-dismiss:hover {
  background: rgba(247, 242, 233, 0.2);
}

/* Responsive */
@media (max-width: 640px) {
  .banner-container {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
  }

  .banner-icon {
    align-self: flex-start;
  }

  .btn-retry,
  .btn-dismiss {
    align-self: flex-end;
  }

  .message-title {
    font-size: 14px;
  }

  .message-description {
    font-size: 13px;
  }
}
</style>