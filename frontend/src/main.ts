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
