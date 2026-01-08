<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '../stores/user'
import { useCartStore } from '../stores/cart'
import NotificationPermission from '../components/NotificationPermission.vue'

const { t, locale } = useI18n()
const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const cartStore = useCartStore()

const showLangMenu = ref(false)
const isScrolled = ref(false)

const currentLanguageCode = computed(() => locale.value.toUpperCase())

const languages = [
  { code: 'zh', label: '中文' },
  { code: 'en', label: 'English' },
  { code: 'de', label: 'Deutsch' }
]

function switchLanguage(code: string) {
  locale.value = code
  localStorage.setItem('preferred-language', code)
  showLangMenu.value = false
}

const cartItemCount = computed(() => cartStore.totalItems)

function isActive(path: string) {
  return route.path === path
}

function handleScroll() {
  isScrolled.value = window.scrollY > 20
}

onMounted(() => {
  cartStore.init()
  window.addEventListener('scroll', handleScroll)
})

onUnmounted(() => {
  window.removeEventListener('scroll', handleScroll)
})
</script>

<template>
  <div class="layout">
    <!-- Top Navigation -->
    <header class="header-premium" :class="{ 'is-scrolled': isScrolled }">
      <div class="header-inner">
        <router-link to="/" class="brand-logo">
          <span class="gold-text">GOLD</span>
          <span class="white-text">SUSHI</span>
        </router-link>

        <div class="header-actions">
          <!-- Language Switcher -->
          <div class="premium-lang">
            <button class="lang-toggle" @click="showLangMenu = !showLangMenu">
              {{ currentLanguageCode }}
            </button>
            <div v-show="showLangMenu" class="lang-dropdown-premium">
              <button 
                v-for="l in languages" 
                :key="l.code" 
                @click="switchLanguage(l.code)"
                :class="{ active: locale === l.code }"
              >
                {{ l.label }}
              </button>
            </div>
          </div>

          <!-- Cart Icon -->
          <router-link to="/cart" class="icon-btn-premium">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M6 2L3 6v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6l-3-4Z"></path>
              <line x1="3" y1="6" x2="21" y2="6"></line>
              <path d="M16 10a4 4 0 0 1-8 0"></path>
            </svg>
            <span v-if="cartItemCount > 0" class="badge-gold">{{ cartItemCount }}</span>
          </router-link>

          <!-- User Icon -->
          <router-link v-if="userStore.isLoggedIn" to="/profile" class="icon-btn-premium user-av">
            <div class="av-circle">{{ userStore.user?.name?.charAt(0) }}</div>
          </router-link>
          <router-link v-else to="/login" class="login-link-premium">
            {{ t('auth.login') }}
          </router-link>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main class="main-content-premium">
      <slot></slot>
    </main>

    <!-- Notification Permission Prompt (Mobile/Tablet Only) -->
    <NotificationPermission />

    <!-- Bottom Navigation (Mobile) -->
    <nav class="bottom-nav-premium">
      <router-link to="/" class="b-nav-item" :class="{ active: isActive('/') }">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path>
        </svg>
      </router-link>
      
      <router-link to="/menu" class="b-nav-item" :class="{ active: isActive('/menu') }">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M3 3h18v18H3zM3 9h18M3 15h18M9 3v18M15 3v18"></path>
        </svg>
      </router-link>

      <router-link to="/cart" class="b-nav-item" :class="{ active: isActive('/cart') }">
        <div class="cart-box">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="22 7 13.5 1 5 7"></polyline>
            <path d="M2 7H22V21H2z"></path>
          </svg>
          <span v-if="cartItemCount > 0" class="mini-badge">{{ cartItemCount }}</span>
        </div>
      </router-link>

      <router-link v-if="userStore.isLoggedIn" to="/orders" class="b-nav-item" :class="{ active: isActive('/orders') }">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect>
          <line x1="8" y1="10" x2="16" y2="10"></line>
          <line x1="8" y1="14" x2="16" y2="14"></line>
        </svg>
      </router-link>

      <router-link to="/profile" class="b-nav-item" :class="{ active: isActive('/profile') }">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path>
          <circle cx="12" cy="7" r="4"></circle>
        </svg>
      </router-link>
    </nav>

    <!-- Global Footer -->
    <footer class="footer-premium">
      <div class="footer-inner">
        <div class="footer-logo">GOLD SUSHI CLUB</div>
        <div class="footer-links">
          <router-link to="/privacy">{{ t('footer.privacy') }}</router-link>
          <router-link to="/impressum">{{ t('footer.impressum') }}</router-link>
          <router-link to="/about">{{ t('footer.about') }}</router-link>
        </div>
        <p class="copyright">© 2025 PREMIUM EXPERIENCE. ALL RIGHTS RESERVED.</p>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.layout {
  background-color: #050505;
  height: 100vh;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
}

/* ========== Header ========== */
.header-premium {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 1000;
  padding: 5px 0;
  transition: all 0.3s ease;
}

.header-premium.is-scrolled {
  background: rgba(0, 0, 0, 0.85);
  backdrop-filter: blur(10px);
  padding: 12px 0;
  border-bottom: 1px solid rgba(212, 175, 55, 0.1);
}

.header-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.brand-logo {
  text-decoration: none;
  font-family: 'Playfair Display', serif;
  font-weight: 700;
  letter-spacing: 0.15em;
  font-size: 20px;
}

.brand-logo .gold-text { color: var(--color-gold); }
.brand-logo .white-text { color: #fff; margin-left: 4px; }

.header-actions {
  display: flex;
  align-items: center;
  gap: 20px;
}

@media (max-width: 480px) {
  .header-actions {
    gap: 12px;
  }
}

/* Lang Switcher */
.premium-lang { position: relative; }
.lang-toggle {
  background: none;
  border: 1px solid #333;
  color: #fff;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 700;
  cursor: pointer;
}

.lang-dropdown-premium {
  position: absolute;
  top: 100%;
  right: 0;
  background: #111;
  border: 1px solid #222;
  border-radius: 8px;
  margin-top: 8px;
  overflow: hidden;
  box-shadow: 0 10px 30px rgba(0,0,0,0.5);
}

.lang-dropdown-premium button {
  display: block;
  width: 100%;
  padding: 10px 20px;
  background: none;
  border: none;
  color: #888;
  font-size: 12px;
  cursor: pointer;
  text-align: left;
}

.lang-dropdown-premium button.active { color: var(--color-gold); font-weight: 700; }
.lang-dropdown-premium button:hover { background: #1a1a1a; }

/* Icon Buttons */
.icon-btn-premium {
  position: relative;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: color 0.3s ease;
}

.icon-btn-premium:hover { color: var(--color-gold); }

.badge-gold {
  position: absolute;
  top: -6px;
  right: -8px;
  background: var(--gradient-gold);
  color: #000;
  font-size: 9px;
  font-weight: 800;
  min-width: 14px;
  height: 14px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.user-av .av-circle {
  width: 32px;
  height: 32px;
  background: #111;
  border: 1px solid #333;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  font-weight: 700;
}

.login-link-premium {
  font-size: 12px;
  font-weight: 700;
  color: var(--color-gold);
  text-decoration: none;
  letter-spacing: 0.1em;
}

@media (max-width: 480px) {
  .login-link-premium {
    font-size: 10px;
  }
  .brand-logo {
    font-size: 16px;
  }
}

/* ========== Main Content ========== */
.main-content-premium {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  padding-top: 45px; /* Header height */
  padding-bottom: 80px; /* Bottom nav height */
}

@media (min-width: 768px) {
  .main-content-premium {
    padding-bottom: 0;
  }
  -webkit-overflow-scrolling: touch;
  overscroll-behavior: contain;
}

/* ========== Bottom Nav ========== */
.bottom-nav-premium {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  height: 70px;
  background: #000;
  display: flex;
  justify-content: space-around;
  align-items: center;
  border-top: 1px solid rgba(255, 255, 255, 0.05);
  padding-bottom: 5px;
  z-index: 1000;
}

.b-nav-item {
  color: #444;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 50px;
  height: 50px;
  border-radius: 50%;
  transition: all 0.3s ease;
}

.b-nav-item.active { color: var(--color-gold); }

.cart-box { position: relative; }
.mini-badge {
  position: absolute;
  top: -4px;
  right: -4px;
  background: var(--color-gold);
  color: #000;
  font-size: 8px;
  font-weight: 900;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

@media (min-width: 768px) {
  .bottom-nav-premium { display: none; }
}

/* ========== Footer ========== */
.footer-premium {
  background: #0a0a0a;
  padding: 60px 20px 100px;
  border-top: 1px solid rgba(255, 255, 255, 0.03);
}

.footer-inner {
  max-width: 600px;
  margin: 0 auto;
  text-align: center;
}

.footer-logo {
  font-family: 'Playfair Display', serif;
  font-size: 16px;
  letter-spacing: 0.2em;
  color: var(--color-gold);
  margin-bottom: 24px;
}

.footer-links {
  display: flex;
  justify-content: center;
  gap: 24px;
  margin-bottom: 24px;
}

.footer-links a {
  font-size: 11px;
  color: #444;
  text-decoration: none;
  text-transform: uppercase;
  letter-spacing: 0.1em;
}

.footer-links a:hover { color: #fff; }

.copyright {
  font-size: 9px;
  color: #222;
  letter-spacing: 0.1em;
}

@media (max-width: 480px) {
  .footer-links {
    flex-direction: column;
    gap: 16px;
  }
}
</style>
