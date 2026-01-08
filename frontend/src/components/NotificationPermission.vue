<template>
  <div v-if="showPermissionPrompt" class="notification-permission-prompt">
    <div class="permission-overlay" @click="handleDismiss"></div>
    <div class="permission-modal">
      <div class="modal-header">
        <div class="modal-icon">
          <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/>
            <path d="M13.73 21a2 2 0 0 1-3.46 0"/>
          </svg>
        </div>
        <button @click="handleDismiss" class="btn-close">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <line x1="18" y1="6" x2="6" y2="18"/>
            <line x1="6" y1="6" x2="18" y2="18"/>
          </svg>
        </button>
      </div>

      <div class="modal-body">
        <h3>{{ t('pwa.notificationTitle') }}</h3>
        <p class="modal-description">
          {{ t('pwa.notificationDescription') }}
        </p>

        <div class="benefits-list">
          <div class="benefit-item">
            <div class="benefit-icon">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/>
                <polyline points="22 4 12 14.01 9 11.01"/>
              </svg>
            </div>
            <span>{{ t('pwa.benefitOrders') }}</span>
          </div>
          <div class="benefit-item">
            <div class="benefit-icon">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/>
                <polyline points="22 4 12 14.01 9 11.01"/>
              </svg>
            </div>
            <span>{{ t('pwa.benefitActivities') }}</span>
          </div>
          <div class="benefit-item">
            <div class="benefit-icon">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/>
                <polyline points="22 4 12 14.01 9 11.01"/>
              </svg>
            </div>
            <span>{{ t('pwa.benefitPromotions') }}</span>
          </div>
        </div>
      </div>

      <div class="modal-footer">
        <button @click="handleAllow" class="btn-allow" :disabled="isLoading">
          {{ isLoading ? t('pwa.requesting') : t('pwa.allowButton') }}
        </button>
        <button @click="handleAskLater" class="btn-later">
          {{ t('pwa.askLaterButton') }}
        </button>
      </div>

      <!-- Settings Entry (shown after permission granted) -->
      <div v-if="permissionStatus.granted" class="settings-entry">
        <router-link to="/profile" class="settings-link">
          {{ t('pwa.notificationSettings') }}
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="9 18 15 12 9 6"/>
          </svg>
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { pushService } from '@/services/push'
import { isMobileOrTablet } from '@/utils/device'

const { t } = useI18n()
const router = useRouter()

// State
const showPermissionPrompt = ref(false)
const isLoading = ref(false)
const askLaterCount = ref(0)

// Computed
const permissionStatus = computed(() => pushService.getPermissionStatus())

// Load ask later count from localStorage
const loadAskLaterCount = () => {
  const count = localStorage.getItem('push-notification-ask-later-count')
  if (count) {
    askLaterCount.value = parseInt(count, 10)
  }
}

// Save ask later count to localStorage
const saveAskLaterCount = () => {
  localStorage.setItem(
    'push-notification-ask-later-count',
    askLaterCount.value.toString()
  )
}

// Check if we should show the prompt
const shouldShowPrompt = () => {
  // Only show on mobile/tablet
  if (!isMobileOrTablet()) {
    return false
  }

  // Only show if push is supported
  if (!pushService.isPushSupported()) {
    return false
  }

  // Don't show if already granted
  if (permissionStatus.value.granted) {
    return false
  }

  // Don't show if denied
  if (permissionStatus.value.denied) {
    return false
  }

  // Don't show if user has asked too many times (max 3)
  if (askLaterCount.value >= 3) {
    return false
  }

  return true
}

// Handle allow button click
const handleAllow = async () => {
  isLoading.value = true

  try {
    // Request permission
    const permission = await pushService.requestPermission()

    if (permission === 'granted') {
      // Subscribe to push notifications
      await pushService.subscribe()

      // Setup listeners
      pushService.setupPushListeners()

      console.log('Push notifications enabled')
    } else {
      console.log('Push notification permission denied')
    }

    // Hide prompt
    showPermissionPrompt.value = false
  } catch (error) {
    console.error('Error enabling push notifications:', error)
  } finally {
    isLoading.value = false
  }
}

// Handle ask later button click
const handleAskLater = () => {
  showPermissionPrompt.value = false
  askLaterCount.value++
  saveAskLaterCount()
}

// Handle dismiss
const handleDismiss = () => {
  showPermissionPrompt.value = false
}

// Lifecycle
onMounted(() => {
  loadAskLaterCount()

  // Check if we should show the prompt
  if (shouldShowPrompt()) {
    // Show after 5 seconds
    setTimeout(() => {
      if (shouldShowPrompt()) {
        showPermissionPrompt.value = true
      }
    }, 5000)
  }
})
</script>

<style scoped>
.notification-permission-prompt {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 10000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.permission-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(5, 5, 5, 0.8);
  backdrop-filter: blur(4px);
}

.permission-modal {
  position: relative;
  background: linear-gradient(135deg, #1a1a1a 0%, #050505 100%);
  border: 2px solid #D4AF37;
  border-radius: 20px;
  padding: 32px;
  max-width: 420px;
  width: 100%;
  box-shadow: 0 20px 60px rgba(212, 175, 55, 0.3);
  animation: modalSlideIn 0.3s ease-out;
}

@keyframes modalSlideIn {
  from {
    transform: translateY(20px);
    opacity: 0;
  }
  to {
    transform: translateY(0);
    opacity: 1;
  }
}

.modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 24px;
}

.modal-icon {
  color: #D4AF37;
}

.btn-close {
  background: transparent;
  border: none;
  color: #F7F2E9;
  cursor: pointer;
  padding: 8px;
  border-radius: 50%;
  transition: all 0.2s;
}

.btn-close:hover {
  background: rgba(247, 242, 233, 0.1);
}

.modal-body {
  margin-bottom: 24px;
}

.modal-body h3 {
  color: #D4AF37;
  font-size: 24px;
  font-weight: 600;
  margin: 0 0 12px 0;
}

.modal-description {
  color: #F7F2E9;
  font-size: 15px;
  line-height: 1.6;
  margin: 0 0 20px 0;
  opacity: 0.9;
}

.benefits-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.benefit-item {
  display: flex;
  align-items: center;
  gap: 12px;
  color: #F7F2E9;
  font-size: 14px;
}

.benefit-icon {
  flex-shrink: 0;
  color: #D4AF37;
}

.modal-footer {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.btn-allow {
  background: #D4AF37;
  color: #050505;
  border: none;
  padding: 14px 24px;
  border-radius: 10px;
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-allow:hover:not(:disabled) {
  background: #e5c349;
  transform: translateY(-1px);
}

.btn-allow:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-later {
  background: transparent;
  color: #F7F2E9;
  border: 1px solid rgba(247, 242, 233, 0.3);
  padding: 12px 24px;
  border-radius: 10px;
  font-size: 15px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-later:hover {
  background: rgba(247, 242, 233, 0.1);
}

.settings-entry {
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid rgba(212, 175, 55, 0.2);
}

.settings-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: #D4AF37;
  text-decoration: none;
  font-size: 14px;
  padding: 8px 0;
  transition: all 0.2s;
}

.settings-link:hover {
  color: #e5c349;
  padding-left: 4px;
}

/* Responsive */
@media (max-width: 640px) {
  .permission-modal {
    padding: 24px;
  }

  .modal-body h3 {
    font-size: 20px;
  }

  .modal-description {
    font-size: 14px;
  }
}
</style>