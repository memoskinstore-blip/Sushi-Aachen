import './assets/main.css'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'

import App from './App.vue'
import router from './router'

// 同步加载语言文件
import zh from './locales/zh.json'
import de from './locales/de.json'
import en from './locales/en.json'

// 设备检测工具
import { isMobileOrTablet } from './utils/device'

// 从本地存储获取保存的语言偏好
const savedLocale = localStorage.getItem('preferred-language') || 'de'

const i18n = createI18n({
  legacy: false,
  locale: savedLocale,
  fallbackLocale: 'en',
  messages: { zh, de, en }
})

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(i18n)

app.mount('#app')

// Service Worker Registration (Mobile/Tablet Only)
// Only register Service Worker on mobile and tablet devices
if ('serviceWorker' in navigator && isMobileOrTablet()) {
  window.addEventListener('load', async () => {
    try {
      const registration = await navigator.serviceWorker.register('/sw.js', {
        scope: '/'
      })

      console.log('SW registered: ', registration)

      // Check for updates
      registration.addEventListener('updatefound', () => {
        const newWorker = registration.installing
        if (newWorker) {
          newWorker.addEventListener('statechange', () => {
            if (newWorker.state === 'installed' && navigator.serviceWorker.controller) {
              // New version available
              console.log('New Service Worker available')
              // Dispatch custom event for App.vue to handle
              window.dispatchEvent(new CustomEvent('sw-update-available'))
            }
          })
        }
      })

      // Handle controller change (new SW activated)
      navigator.serviceWorker.addEventListener('controllerchange', () => {
        console.log('Service Worker controller changed')
        // Reload the page to use the new Service Worker
        window.location.reload()
      })

    } catch (error) {
      console.error('SW registration failed: ', error)
    }
  })
} else {
  console.log('Service Worker not registered: Not a mobile/tablet device or not supported')
}
