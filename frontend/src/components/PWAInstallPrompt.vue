<template>
  <div v-if="showInstallPrompt" class="pwa-install-prompt">
    <!-- Desktop/Android Install Banner -->
    <div v-if="!isIOS" class="install-banner">
      <div class="banner-content">
        <div class="app-icon">
          <svg width="48" height="48" viewBox="0 0 192 192" fill="none">
            <rect width="192" height="192" rx="24" fill="#D4AF37"/>
            <path d="M96 48C69.5 48 48 69.5 48 96s21.5 48 48 48 48-21.5 48-48S122.5 48 96 48zm0 84c-19.9 0-36-16.1-36-36s16.1-36 36-36 36 16.1 36 36-16.1 36-36 36z" fill="#050505"/>
          </svg>
        </div>
        <div class="banner-text">
          <h3>{{ t('pwa.installTitle') }}</h3>
          <p>{{ t('pwa.installDescription') }}</p>
        </div>
        <div class="banner-actions">
          <button @click="handleInstall" class="btn-install">
            {{ t('pwa.installButton') }}
          </button>
          <button @click="handleDismiss" class="btn-dismiss">
            {{ t('pwa.dismissButton') }}
          </button>
        </div>
      </div>
    </div>

    <!-- iOS Installation Guide -->
    <div v-if="isIOSDevice" class="ios-install-guide">
      <div class="guide-content">
        <button @click="handleDismiss" class="btn-close">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <line x1="18" y1="6" x2="6" y2="18"></line>
            <line x1="6" y1="6" x2="18" y2="18"></line>
          </svg>
        </button>
        <div class="guide-icon">
          <svg width="64" height="64" viewBox="0 0 192 192" fill="none">
            <rect width="192" height="192" rx="24" fill="#D4AF37"/>
            <path d="M96 48C69.5 48 48 69.5 48 96s21.5 48 48 48 48-21.5 48-48S122.5 48 96 48zm0 84c-19.9 0-36-16.1-36-36s16.1-36 36-36 36 16.1 36 36-16.1 36-36 36z" fill="#050505"/>
          </svg>
        </div>
        <h3>{{ t('pwa.iosInstallTitle') }}</h3>
        <div class="guide-steps">
          <div class="step">
            <div class="step-number">1</div>
            <div class="step-text">{{ t('pwa.iosStep1') }}</div>
          </div>
          <div class="step">
            <div class="step-number">2</div>
            <div class="step-text">{{ t('pwa.iosStep2') }}</div>
          </div>
          <div class="step">
            <div class="step-number">3</div>
            <div class="step-text">{{ t('pwa.iosStep3') }}</div>
          </div>
        </div>
        <button @click="handleDismiss" class="btn-later">
          {{ t('pwa.askLaterButton') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { isIOS, isMobileOrTablet } from '@/utils/device'

const { t } = useI18n()

// State
const showInstallPrompt = ref(false)
const deferredPrompt = ref<any>(null)
const dismissalCount = ref(0)

// Check if device is iOS
const isIOSDevice = isIOS()

// Load dismissal count from localStorage
const loadDismissalCount = () => {
  const count = localStorage.getItem('pwa-install-dismissal-count')
  if (count) {
    dismissalCount.value = parseInt(count, 10)
  }
}

// Save dismissal count to localStorage
const saveDismissalCount = () => {
  localStorage.setItem('pwa-install-dismissal-count', dismissalCount.value.toString())
}

// Handle beforeinstallprompt event
const handleBeforeInstallPrompt = (e: Event) => {
  // Only show on mobile/tablet devices
  if (!isMobileOrTablet()) {
    return
  }

  // Prevent Chrome 67 and earlier from automatically showing the prompt
  e.preventDefault()

  // Stash the event so it can be triggered later
  deferredPrompt.value = e

  // Check if we've dismissed too many times (max 3)
  if (dismissalCount.value >= 3) {
    return
  }

  // Show the install prompt
  showInstallPrompt.value = true
}

// Handle install button click
const handleInstall = async () => {
  if (!deferredPrompt.value) {
    return
  }

  // Show the install prompt
  deferredPrompt.value.prompt()

  // Wait for the user to respond to the prompt
  const { outcome } = await deferredPrompt.value.userChoice

  if (outcome === 'accepted') {
    console.log('User accepted the install prompt')
    // Hide the prompt
    showInstallPrompt.value = false
  } else {
    console.log('User dismissed the install prompt')
  }

  // Clear the deferredPrompt
  deferredPrompt.value = null
}

// Handle dismiss button click
const handleDismiss = () => {
  showInstallPrompt.value = false
  dismissalCount.value++
  saveDismissalCount()
}

// Handle app installed event
const handleAppInstalled = () => {
  console.log('PWA was installed')
  showInstallPrompt.value = false
  // Reset dismissal count
  dismissalCount.value = 0
  saveDismissalCount()
}

// Lifecycle hooks
onMounted(() => {
  // Only proceed on mobile/tablet devices
  if (!isMobileOrTablet()) {
    return
  }

  // Load dismissal count
  loadDismissalCount()

  // Listen for beforeinstallprompt event
  window.addEventListener('beforeinstallprompt', handleBeforeInstallPrompt)

  // Listen for appinstalled event
  window.addEventListener('appinstalled', handleAppInstalled)

  // For iOS, show the guide after 3 seconds (simulated)
  if (isIOSDevice && dismissalCount.value < 3) {
    setTimeout(() => {
      showInstallPrompt.value = true
    }, 3000)
  }
})

onUnmounted(() => {
  window.removeEventListener('beforeinstallprompt', handleBeforeInstallPrompt)
  window.removeEventListener('appinstalled', handleAppInstalled)
})
</script>

<style scoped>
.pwa-install-prompt {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 9999;
}

/* Install Banner (Android/Desktop) */
.install-banner {
  background: linear-gradient(135deg, #050505 0%, #1a1a1a 100%);
  border-top: 2px solid #D4AF37;
  padding: 16px;
  box-shadow: 0 -4px 20px rgba(212, 175, 55, 0.3);
  animation: slideUp 0.3s ease-out;
}

@keyframes slideUp {
  from {
    transform: translateY(100%);
    opacity: 0;
  }
  to {
    transform: translateY(0);
    opacity: 1;
  }
}

.banner-content {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  gap: 16px;
}

.app-icon {
  flex-shrink: 0;
}

.banner-text {
  flex: 1;
  min-width: 0;
}

.banner-text h3 {
  color: #D4AF37;
  font-size: 18px;
  font-weight: 600;
  margin: 0 0 4px 0;
}

.banner-text p {
  color: #F7F2E9;
  font-size: 14px;
  margin: 0;
  opacity: 0.9;
}

.banner-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.btn-install {
  background: #D4AF37;
  color: #050505;
  border: none;
  padding: 10px 20px;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-install:hover {
  background: #e5c349;
  transform: translateY(-1px);
}

.btn-install:active {
  transform: translateY(0);
}

.btn-dismiss {
  background: transparent;
  color: #F7F2E9;
  border: 1px solid rgba(247, 242, 233, 0.3);
  padding: 10px 16px;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-dismiss:hover {
  background: rgba(247, 242, 233, 0.1);
}

/* iOS Installation Guide */
.ios-install-guide {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(5, 5, 5, 0.95);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 10000;
  padding: 20px;
  animation: fadeIn 0.3s ease-out;
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

.guide-content {
  background: linear-gradient(135deg, #1a1a1a 0%, #050505 100%);
  border: 2px solid #D4AF37;
  border-radius: 20px;
  padding: 32px;
  max-width: 400px;
  width: 100%;
  position: relative;
  box-shadow: 0 20px 60px rgba(212, 175, 55, 0.3);
}

.btn-close {
  position: absolute;
  top: 16px;
  right: 16px;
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

.guide-icon {
  text-align: center;
  margin-bottom: 24px;
}

.guide-content h3 {
  color: #D4AF37;
  font-size: 24px;
  font-weight: 600;
  text-align: center;
  margin: 0 0 24px 0;
}

.guide-steps {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-bottom: 24px;
}

.step {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.step-number {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  background: #D4AF37;
  color: #050505;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 16px;
}

.step-text {
  color: #F7F2E9;
  font-size: 15px;
  line-height: 1.5;
  flex: 1;
  padding-top: 4px;
}

.btn-later {
  width: 100%;
  background: transparent;
  color: #F7F2E9;
  border: 1px solid rgba(247, 242, 233, 0.3);
  padding: 12px;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-later:hover {
  background: rgba(247, 242, 233, 0.1);
}

/* Responsive */
@media (max-width: 640px) {
  .banner-content {
    flex-direction: column;
    align-items: stretch;
  }

  .banner-actions {
    flex-direction: column;
  }

  .btn-install,
  .btn-dismiss {
    width: 100%;
  }

  .guide-content {
    padding: 24px;
  }
}
</style>