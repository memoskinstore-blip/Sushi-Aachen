<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useUserStore } from '../../stores/user'
import api from '../../services/api'

const { t } = useI18n()
const router = useRouter()
const userStore = useUserStore()

const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleLogin() {
  error.value = ''
  loading.value = true

  try {
    const response = await api.post('/api/admin/login', {
      username: username.value,
      password: password.value
    })

    // 后端返回格式: { token, admin }
    if (response.data.token) {
      localStorage.setItem('admin_token', response.data.token)
      localStorage.setItem('admin_user', JSON.stringify(response.data.admin))
      router.push('/admin/dashboard')
    } else {
      error.value = t('auth.invalidCredentials')
    }
  } catch (e: any) {
    error.value = e.message || t('common.error')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="admin-login">
    <div class="login-card">
      <h1>{{ t('app.name') }} - Admin</h1>
      <p>{{ t('auth.loginTitle') }}</p>
      
      <form @submit.prevent="handleLogin">
        <div class="form-group">
          <label>{{ t('auth.username') }}</label>
          <input v-model="username" type="text" required />
        </div>
        
        <div class="form-group">
          <label>{{ t('auth.password') }}</label>
          <input v-model="password" type="password" required />
        </div>
        
        <div v-if="error" class="error">{{ error }}</div>
        
        <button type="submit" :disabled="loading">
          {{ loading ? t('common.loading') : t('auth.loginBtn') }}
        </button>
      </form>
      
      <router-link to="/" class="back-link">{{ t('actions.back') }}</router-link>
    </div>
  </div>
</template>

<style scoped>
.admin-login {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #ff6b35 0%, #f7931e 100%);
}

.login-card {
  background: white;
  padding: 40px;
  border-radius: 16px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
  width: 100%;
  max-width: 400px;
  text-align: center;
}

h1 {
  color: #ff6b35;
  margin-bottom: 8px;
}

.form-group {
  margin-bottom: 20px;
  text-align: left;
}

label {
  display: block;
  margin-bottom: 8px;
  color: #333;
  font-weight: 500;
}

input {
  width: 100%;
  padding: 12px 16px;
  border: 2px solid #e0e0e0;
  border-radius: 8px;
  font-size: 16px;
  transition: border-color 0.3s;
}

input:focus {
  outline: none;
  border-color: #ff6b35;
}

.error {
  color: #f44336;
  margin-bottom: 16px;
  padding: 12px;
  background: #ffebee;
  border-radius: 8px;
}

button {
  width: 100%;
  padding: 14px;
  background: #ff6b35;
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.3s;
}

button:hover:not(:disabled) {
  background: #e55a2b;
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.back-link {
  display: block;
  margin-top: 20px;
  color: #666;
  text-decoration: none;
}

.back-link:hover {
  color: #ff6b35;
}
</style>
