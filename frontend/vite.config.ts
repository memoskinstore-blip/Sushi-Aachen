import { fileURLToPath, URL } from 'node:url'
import { readFileSync, existsSync } from 'fs'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { VitePWA } from 'vite-plugin-pwa'
import path from 'path'

// 检查是否存在自签名证书
const certPath = path.resolve(__dirname, 'cert.pem')
const keyPath = path.resolve(__dirname, 'key.pem')
const hasHttpsCert = existsSync(certPath) && existsSync(keyPath)

const httpsConfig = hasHttpsCert ? {
  https: {
    cert: readFileSync(certPath),
    key: readFileSync(keyPath),
  },
} : {}

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    VitePWA({
      registerType: 'autoUpdate',
      includeAssets: ['favicon.ico', 'icons/*.svg'],
      manifest: false, // Use our custom manifest.webmanifest file
      workbox: {
        // 性能优化：缓存策略
        runtimeCaching: [
          {
            // 缓存图片 - StaleWhileRevalidate 策略，按尺寸分级缓存
            urlPattern: /\.(?:png|jpg|jpeg|svg|gif|webp|ico)$/,
            handler: 'StaleWhileRevalidate',
            options: {
              cacheName: 'image-cache',
              expiration: {
                maxEntries: 200,
                maxAgeSeconds: 7 * 24 * 60 * 60, // 7天
                purgeOnQuotaError: true,
              },
              cacheableResponse: {
                statuses: [0, 200],
              },
            },
          },
          {
            // 缓存字体 - CacheFirst 策略
            urlPattern: /\.(?:woff|woff2|ttf|eot)$/,
            handler: 'CacheFirst',
            options: {
              cacheName: 'font-cache',
              expiration: {
                maxEntries: 30,
                maxAgeSeconds: 30 * 24 * 60 * 60, // 30天
              },
            },
          },
          {
            // 缓存菜单数据 - NetworkFirst 策略
            urlPattern: ({ url }) => {
              return url.pathname === '/api/menu' || url.pathname.startsWith('/api/categories')
            },
            handler: 'NetworkFirst',
            options: {
              cacheName: 'menu-cache',
              expiration: {
                maxEntries: 10,
                maxAgeSeconds: 10 * 60, // 10分钟
              },
              networkTimeoutSeconds: 5,
            },
          },
          {
            // 缓存活动数据 - StaleWhileRevalidate 策略
            urlPattern: ({ url }) => {
              return url.pathname.startsWith('/api/activities') || url.pathname.startsWith('/api/seckill')
            },
            handler: 'StaleWhileRevalidate',
            options: {
              cacheName: 'activities-cache',
              expiration: {
                maxEntries: 20,
                maxAgeSeconds: 5 * 60, // 5分钟
              },
            },
          },
          {
            // 缓存其他 API 响应 - NetworkFirst 策略
            urlPattern: /^\/api\//,
            handler: 'NetworkFirst',
            options: {
              cacheName: 'api-cache',
              expiration: {
                maxEntries: 50,
                maxAgeSeconds: 5 * 60, // 5分钟
              },
              networkTimeoutSeconds: 10,
            },
          },
        ],
        // 预缓存关键资源
        globPatterns: [
          '**/*.{js,css,html,ico,png,svg}',
        ],
        // 缓存版本控制
        cleanupOutdatedCaches: true,
        // 性能优化：跳过等待
        skipWaiting: true,
        clientsClaim: true,
      },
    }),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
  },
  // 性能优化：构建配置
  build: {
    // 代码分割优化
    rollupOptions: {
      output: {
        manualChunks: {
          // 核心框架
          'vendor-core': ['vue', 'vue-router', 'pinia'],
          // 国际化
          'vendor-i18n': ['vue-i18n'],
          // HTTP 客户端
          'vendor-http': ['axios'],
          // PWA
          // 'vendor-pwa': ['vite-plugin-pwa/workbox-window'], // Removed - causes build error
        },
        // 优化块名称
        chunkFileNames: 'assets/[name]-[hash].js',
        entryFileNames: 'assets/[name]-[hash].js',
        assetFileNames: 'assets/[name]-[hash].[ext]',
      },
    },
    // 压缩配置
    minify: 'terser',
    terserOptions: {
      compress: {
        drop_console: true, // 生产环境移除 console
        drop_debugger: true,
        pure_funcs: ['console.log', 'console.info'],
      },
    },
    // CSS 代码分割
    cssCodeSplit: true,
    // 资源内联阈值
    assetsInlineLimit: 4096, // 4KB 以下内联
  },
  // 性能优化：开发服务器
  server: {
    port: 5173,
    host: true,
    ...httpsConfig,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
  // 性能优化：依赖优化
  optimizeDeps: {
    include: ['vue', 'vue-router', 'pinia', 'vue-i18n', 'axios'],
    // 预构建优化
    esbuildOptions: {
      // 移除 console
      drop: ['console', 'debugger'],
    },
  },
})
