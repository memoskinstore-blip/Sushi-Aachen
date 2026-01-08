<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { computed } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import BaseLayout from './layouts/BaseLayout.vue'
import PWAInstallPrompt from './components/PWAInstallPrompt.vue'
import OfflineBanner from './components/OfflineBanner.vue'
import { isMobileOrTablet } from './utils/device'

const route = useRoute()
const isAdminRoute = computed(() => route.path.startsWith('/admin'))

// PWA Update State
const showUpdatePrompt = ref(false)
const refreshing = ref(false)

// Listen for Service Worker update event
onMounted(() => {
  window.addEventListener('sw-update-available', () => {
    showUpdatePrompt.value = true
  })
})

// Handle update now
const handleUpdateNow = () => {
  refreshing.value = true
  window.location.reload()
}

// Handle update later
const handleUpdateLater = () => {
  showUpdatePrompt.value = false
}
</script>

<template>
  <!-- PWA Components (Mobile/Tablet Only) -->
  <PWAInstallPrompt v-if="isMobileOrTablet()" />
  <OfflineBanner v-if="isMobileOrTablet()" />

  <!-- Service Worker Update Prompt -->
  <div v-if="showUpdatePrompt" class="sw-update-prompt">
    <div class="update-prompt-content">
      <div class="update-icon">
        <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/>
          <polyline points="7 10 12 15 17 10"/>
          <line x1="12" y1="15" x2="12" y2="3"/>
        </svg>
      </div>
      <div class="update-text">
        <h3>Update Available</h3>
        <p>A new version of the app is available.</p>
      </div>
      <div class="update-actions">
        <button @click="handleUpdateNow" class="btn-update-now" :disabled="refreshing">
          {{ refreshing ? 'Updating...' : 'Update Now' }}
        </button>
        <button @click="handleUpdateLater" class="btn-update-later">
          Later
        </button>
      </div>
    </div>
  </div>

  <!-- Admin routes don't use BaseLayout -->
  <component :is="BaseLayout" v-if="!isAdminRoute">
    <RouterView />
  </component>
  <!-- Admin pages render without BaseLayout -->
  <RouterView v-else />
</template>

<style>
#app {
  min-height: 100vh;
}

/* Service Worker Update Prompt */
.sw-update-prompt {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 9999;
  background: linear-gradient(135deg, #050505 0%, #1a1a1a 100%);
  border-top: 2px solid #D4AF37;
  padding: 20px;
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

.update-prompt-content {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  gap: 16px;
}

.update-icon {
  flex-shrink: 0;
  color: #D4AF37;
}

.update-text {
  flex: 1;
}

.update-text h3 {
  color: #D4AF37;
  font-size: 18px;
  font-weight: 600;
  margin: 0 0 4px 0;
}

.update-text p {
  color: #F7F2E9;
  font-size: 14px;
  margin: 0;
  opacity: 0.9;
}

.update-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.btn-update-now {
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

.btn-update-now:hover:not(:disabled) {
  background: #e5c349;
  transform: translateY(-1px);
}

.btn-update-now:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-update-later {
  background: transparent;
  color: #F7F2E9;
  border: 1px solid rgba(247, 242, 233, 0.3);
  padding: 10px 16px;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-update-later:hover {
  background: rgba(247, 242, 233, 0.1);
}

@media (max-width: 640px) {
  .update-prompt-content {
    flex-direction: column;
    align-items: stretch;
  }

  .update-actions {
    flex-direction: column;
  }

  .btn-update-now,
  .btn-update-later {
    width: 100%;
  }
}
</style>
