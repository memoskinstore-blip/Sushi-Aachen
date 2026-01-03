<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useUserStore } from '../stores/user'

const { t } = useI18n()
const router = useRouter()
const userStore = useUserStore()

const name = ref('')
const email = ref('')
const phone = ref('')
const password = ref('')
const confirmPassword = ref('')
const loading = ref(false)
const error = ref('')

async function handleRegister() {
  if (password.value !== confirmPassword.value) {
    error.value = 'Passwords do not match'
    return
  }
  
  loading.value = true
  error.value = ''
  
  try {
    await userStore.register({
      name: name.value,
      email: email.value,
      phone: phone.value,
      password: password.value
    })
    router.push('/')
  } catch (e: any) {
    error.value = e.message || 'Registration failed'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <div class="auth-container">
      <div class="auth-header text-center">
        <router-link to="/" class="brand-link">
          <span class="brand-top">GOLD SUSHI</span>
          <span class="brand-bottom">CLUB</span>
        </router-link>
        <h1 class="auth-title">{{ t('auth.register') }}</h1>
        <p class="auth-subtitle">{{ t('app.tagline') }}</p>
      </div>

      <form @submit.prevent="handleRegister" class="auth-form-premium">
        <div v-if="error" class="auth-error">
          {{ error }}
        </div>

        <div class="input-field">
          <label>{{ t('auth.name') }}</label>
          <div class="input-wrapper">
            <input 
              v-model="name"
              type="text" 
              class="premium-input" 
              required
              placeholder="Your full name"
            />
          </div>
        </div>

        <div class="input-field">
          <label>{{ t('auth.email') }}</label>
          <div class="input-wrapper">
            <input 
              v-model="email"
              type="email" 
              class="premium-input" 
              required
              placeholder="name@example.com"
            />
          </div>
        </div>

        <div class="input-field">
          <label>{{ t('auth.phone') }}</label>
          <div class="input-wrapper">
            <input 
              v-model="phone"
              type="tel" 
              class="premium-input" 
              placeholder="+49 000 0000000"
            />
          </div>
        </div>

        <div class="input-field">
          <label>{{ t('auth.password') }}</label>
          <div class="input-wrapper">
            <input 
              v-model="password"
              type="password" 
              class="premium-input" 
              required
              placeholder="••••••••"
            />
          </div>
        </div>

        <div class="input-field">
          <label>{{ t('auth.confirm_password') }}</label>
          <div class="input-wrapper">
            <input 
              v-model="confirmPassword"
              type="password" 
              class="premium-input" 
              required
              placeholder="••••••••"
            />
          </div>
        </div>

        <button type="submit" class="auth-submit-btn" :disabled="loading">
          <span v-if="loading" class="spinner"></span>
          <span v-else>{{ t('auth.register') }}</span>
        </button>
      </form>

      <div class="auth-footer text-center">
        <p class="auth-switch">
          {{ t('auth.has_account') }}
          <router-link to="/login">{{ t('auth.login_now') }}</router-link>
        </p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.auth-page {
  background-color: #050505;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px 24px;
  color: #fff;
  font-family: 'Inter', sans-serif;
}

.auth-container {
  width: 100%;
  max-width: 400px;
}

/* ========== 品牌标志 ========== */
.brand-link {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 40px;
  text-decoration: none;
}

.brand-top {
  font-family: 'Playfair Display', serif;
  font-size: 28px;
  font-weight: 700;
  letter-spacing: 0.2em;
  color: #fff;
}

.brand-bottom {
  font-size: 12px;
  letter-spacing: 0.8em;
  color: var(--color-gold);
  margin-top: -4px;
  margin-left: 8px;
}

.auth-title {
  font-family: 'Playfair Display', serif;
  font-size: 24px;
  color: var(--color-gold);
  margin-bottom: 8px;
}

.auth-subtitle {
  color: #444;
  font-size: 13px;
  margin-bottom: 48px;
  letter-spacing: 0.1em;
}

/* ========== 表单样式 ========== */
.auth-form-premium {
  display: flex;
  flex-direction: column;
  gap: 20px;
  margin-bottom: 40px;
}

.auth-error {
  padding: 16px;
  background: rgba(255, 77, 77, 0.05);
  border: 1px solid rgba(255, 77, 77, 0.2);
  border-radius: 12px;
  color: #ff4d4d;
  font-size: 13px;
}

.input-field {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.input-field label {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.15em;
  color: #666;
}

.premium-input {
  width: 100%;
  background: #0a0a0a;
  border: 1px solid #1a1a1a;
  border-radius: 16px;
  padding: 16px 20px;
  color: #fff;
  font-size: 15px;
  transition: all 0.3s ease;
}

.premium-input:focus {
  outline: none;
  border-color: var(--color-gold);
  background: #0f0f0f;
}

/* ========== 按钮 ========== */
.auth-submit-btn {
  background: var(--gradient-gold);
  border: none;
  border-radius: 30px;
  padding: 18px;
  color: #000;
  font-weight: 800;
  font-size: 14px;
  letter-spacing: 0.2em;
  text-transform: uppercase;
  cursor: pointer;
  transition: all 0.3s ease;
  margin-top: 12px;
}

.auth-submit-btn:active { transform: scale(0.98); }
.auth-submit-btn:disabled { opacity: 0.6; cursor: not-allowed; }

/* ========== 页脚 ========== */
.auth-footer {
  color: #444;
  font-size: 13px;
}

.auth-switch a {
  color: var(--color-gold);
  text-decoration: none;
  font-weight: 700;
  margin-left: 4px;
}
</style>
