# Sprint 5 设计文档

**提案 ID**: performance-security-deploy  
**版本**: 1.0  
**创建日期**: 2025-12-28  

---

## 1. 性能优化设计

### 1.1 前端性能优化

#### 1.1.1 图片优化

**当前问题**：
- 商品图片未压缩
- 未使用现代图片格式
- 缺少响应式图片策略

**优化方案**：

```typescript
// vite.config.ts 优化配置
export default defineConfig({
  plugins: [
    VitePWA({
      strategies: 'injectManifest',
      injectManifest: {
        maximumFileSizeToCacheInBytes: 5 * 1024 * 1024, // 5MB
      },
      manifest: {
        icons: [
          {
            src: '/icons/icon-192.png',
            sizes: '192x192',
            type: 'image/png',
            purpose: 'any maskable',
          },
        ],
      },
      workbox: {
        // 图片缓存策略：StaleWhileRevalidate
        runtimeCaching: [
          {
            urlPattern: /\.(?:png|jpg|jpeg|svg|gif|webp)$/,
            handler: 'StaleWhileRevalidate',
            options: {
              cacheName: 'image-cache',
              expiration: {
                maxEntries: 50,
                maxAgeSeconds: 7 * 24 * 60 * 60, // 7天
              },
            },
          },
        ],
      },
    }),
  ],
  // 资源压缩
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          vendor: ['vue', 'vue-router', 'pinia'],
          i18n: ['vue-i18n'],
          axios: ['axios'],
        },
      },
    },
  },
})
```

**图片压缩方案**：
- 使用 WebP 格式（比 JPEG 小 25-35%）
- 配置响应式图片 `srcset`
- 懒加载非关键图片

#### 1.1.2 代码分割优化

**当前问题**：
- 单一 bundle 文件过大
- 页面加载时下载了不必要的代码

**优化方案**：

```typescript
// router/index.ts 动态导入优化
const routes = [
  {
    path: '/',
    name: 'home',
    component: () => import(/* webpackChunkName: "home" */ '../views/HomeView.vue')
  },
  {
    path: '/menu',
    name: 'menu',
    component: () => import(/* webpackChunkName: "menu" */ '../views/MenuView.vue')
  },
  // Admin routes - 按需加载
  {
    path: '/admin/dashboard',
    name: 'admin-dashboard',
    component: () => import(/* webpackChunkName: "admin" */ '../views/admin/AdminDashboardView.vue'),
    meta: { requiresAdmin: true }
  },
]
```

**预加载关键路由**：
```html
<!-- index.html -->
<link rel="preload" href="/src/views/MenuView.vue" as="fetch" crossorigin>
```

### 1.2 后端性能优化

#### 1.2.1 数据库索引优化

**当前问题**：
- 缺少复合索引
- 查询未使用索引

**优化方案**：

```go
// internal/repository/product.go
// 产品表索引优化
func InitDB(db *sql.DB) error {
    // 活动商品索引（状态 + 创建时间）
    _, err := db.Exec(`
        CREATE INDEX IF NOT EXISTS idx_products_active_status 
        ON products(is_active, created_at DESC)
    `)
    
    // 分类查询索引
    _, err = db.Exec(`
        CREATE INDEX IF NOT EXISTS idx_products_category 
        ON products(category_id, is_active)
    `)
    
    return err
}

// internal/repository/order.go
// 订单状态索引
func InitDB(db *sql.DB) error {
    // 用户订单索引
    _, err := db.Exec(`
        CREATE INDEX IF NOT EXISTS idx_orders_user_status 
        ON orders(user_id, status, created_at DESC)
    `)
    
    // 管理员列表索引
    _, err = db.Exec(`
        CREATE INDEX IF NOT EXISTS idx_orders_status_created 
        ON orders(status, created_at DESC)
    `)
    
    return err
}
```

#### 1.2.2 Redis 缓存策略

**当前问题**：
- 每次请求都查询数据库
- 高频数据无缓存

**优化方案**：

```go
// internal/service/cache.go
package service

import (
    "context"
    "encoding/json"
    "time"
    
    "github.com/redis/go-redis/v9"
)

type CacheService struct {
    client *redis.Client
}

func NewCacheService() *CacheService {
    return &CacheService{
        client: redis.NewClient(&redis.Options{
            Addr:     "localhost:6379",
            Password: "",
            DB:       0,
        }),
    }
}

// 商品列表缓存 (5分钟)
func (s *CacheService) GetProducts(ctx context.Context, categoryID int64) ([]Product, error) {
    key := fmt.Sprintf("products:category:%d", categoryID)
    data, err := s.client.Get(ctx, key).Bytes()
    if err == nil {
        var products []Product
        json.Unmarshal(data, &products)
        return products, nil
    }
    return nil, err
}

func (s *CacheService) SetProducts(ctx context.Context, categoryID int64, products []Product) error {
    key := fmt.Sprintf("products:category:%d", categoryID)
    data, _ := json.Marshal(products)
    return s.client.Set(ctx, key, data, 5*time.Minute).Err()
}

// 秒杀库存缓存（原子操作）
func (s *CacheService) DecrementSeckillStock(productID int64) (int64, error) {
    key := fmt.Sprintf("seckill:stock:%d", productID)
    return s.client.Decr(ctx, key).Result()
}
```

---

## 2. 安全加固设计

### 2.1 HTTP 安全头配置

```go
// main.go 中间件配置
func SetupMiddleware(r *gin.Engine) {
    // HSTS - 强制 HTTPS
    r.Use(func(c *gin.Context) {
        c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        c.Next()
    })
    
    // CSP - 内容安全策略
    r.Use(func(c *gin.Context) {
        c.Header("Content-Security-Policy", 
            "default-src 'self'; " +
            "script-src 'self' 'unsafe-inline' 'unsafe-eval'; " +
            "style-src 'self' 'unsafe-inline'; " +
            "img-src 'self' data: https:; " +
            "connect-src 'self' https://api.stripe.com; " +
            "frame-src https://js.stripe.com;")
        c.Next()
    })
    
    // X-Content-Type-Options
    r.Use(func(c *gin.Context) {
        c.Header("X-Content-Type-Options", "nosniff")
        c.Next()
    })
    
    // X-Frame-Options
    r.Use(func(c *gin.Context) {
        c.Header("X-Frame-Options", "DENY")
        c.Next()
    })
    
    // X-XSS-Protection
    r.Use(func(c *gin.Context) {
        c.Header("X-XSS-Protection", "1; mode=block")
        c.Next()
    })
}
```

### 2.2 CORS 严格配置

```go
// main.go CORS 配置
func SetupCORS(r *gin.Engine) {
    r.Use(cors.New(cors.Config{
        AllowOrigins: []string{"https://sushi-aachen.de", "http://localhost:5173"},
        AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
        AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
        AllowCredentials: true,
        MaxAge: 12 * time.Hour,
    }))
}
```

### 2.3 Rate Limiting 限流

```go
// middleware/rate_limit.go
package middleware

import (
    "net/http"
    "sync"
    "time"
    
    "github.com/gin-gonic/gin"
)

type RateLimiter struct {
    visitors map[string]*visitor
    mutex    sync.RWMutex
    limit    int           // 每分钟请求数
    duration time.Duration // 时间窗口
}

type visitor struct {
    count     int
    resetTime time.Time
}

func NewRateLimiter(limit int) *RateLimiter {
    return &RateLimiter{
        visitors: make(map[string]*visitor),
        limit:    limit,
        duration: time.Minute,
    }
}

func (rl *RateLimiter) Limit() gin.HandlerFunc {
    return func(c *gin.Context) {
        ip := c.ClientIP()
        
        rl.mutex.Lock()
        v, exists := rl.visitors[ip]
        if !exists || time.Now().After(v.resetTime) {
            rl.visitors[ip] = &visitor{count: 1, resetTime: time.Now().Add(rl.duration)}
            rl.mutex.Unlock()
            c.Next()
            return
        }
        
        v.count++
        if v.count > rl.limit {
            rl.mutex.Unlock()
            c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
                "code": 429,
                "message": "请求过于频繁，请稍后再试",
            })
            return
        }
        rl.mutex.Unlock()
        c.Next()
    }
}
```

### 2.4 输入校验增强

```go
// validators/product.go
package validators

import (
    "regexp"
    "strings"
)

func ValidateProductName(name string) error {
    if len(name) < 1 || len(name) > 100 {
        return errors.New("商品名称长度必须在1-100字符之间")
    }
    // 防止 XSS
    if strings.Contains(name, "<") || strings.Contains(name, ">") {
        return errors.New("商品名称包含非法字符")
    }
    return nil
}

func ValidatePrice(price float64) error {
    if price < 0 || price > 999999.99 {
        return errors.New("价格超出有效范围")
    }
    return nil
}

func ValidateCouponCode(code string) error {
    // 只能包含字母、数字、下划线
    matched, _ := regexp.MatchString(`^[A-Za-z0-9_]+$`, code)
    if !matched {
        return errors.New("优惠码只能包含字母、数字和下划线")
    }
    return nil
}
```

---

## 3. 负载测试设计

### 3.1 k6 测试脚本

```javascript
// load-test.js
import http from 'k6/http';
import { check, sleep } from 'k6';
import { RateThreshold } from 'k6/metrics';

// 自定义指标
const errorRate = new Rate('errors');
const responseTime = new Trend('response_time');

// 测试配置
export const options = {
  stages: [
    { duration: '2m', target: 100 },   // 预热
    { duration: '5m', target: 500 },   // 爬坡
    { duration: '5m', target: 1000 },  // 峰值
    { duration: '2m', target: 0 },     // 下降
  ],
  thresholds: {
    http_req_duration: ['p(99)<1000'],  // 99% 响应 < 1s
    errors: ['rate<0.01'],              // 错误率 < 1%
  },
};

// 测试场景1：秒杀接口
export function testSeckill() {
  const url = 'http://localhost:8080/api/seckill';
  const payload = JSON.stringify({
    product_id: 1,
    quantity: 1,
  });
  
  const params = {
    headers: { 'Content-Type': 'application/json' },
  };
  
  const res = http.post(url, payload, params);
  
  check(res, {
    'status is 200': (r) => r.status === 200 || r.status === 400 || r.status === 409,
    'response time < 500ms': (r) => r.timings.duration < 500,
  }) || errorRate.add(1);
  
  responseTime.add(res.timings.duration);
  sleep(1);
}

// 测试场景2：支付回调
export function testPaymentCallback() {
  const url = 'http://localhost:8080/api/payment/webhook';
  const payload = JSON.stringify({
    type: 'payment_intent.succeeded',
    data: { object: { id: 'pi_test' } },
  });
  
  const params = {
    headers: { 
      'Content-Type': 'application/json',
      'Stripe-Signature': 'test_signature',
    },
  };
  
  const res = http.post(url, payload, params);
  
  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time < 200ms': (r) => r.timings.duration < 200,
  }) || errorRate.add(1);
  
  responseTime.add(res.timings.duration);
  sleep(1);
}

// 测试场景3：登录接口
export function testLogin() {
  const url = 'http://localhost:8080/api/user/login';
  const payload = JSON.stringify({
    email: 'test@example.com',
    password: 'password123',
  });
  
  const params = {
    headers: { 'Content-Type': 'application/json' },
  };
  
  const res = http.post(url, payload, params);
  
  check(res, {
    'status is 200': (r) => r.status === 200 || r.status === 401,
    'response time < 300ms': (r) => r.timings.duration < 300,
  }) || errorRate.add(1);
  
  responseTime.add(res.timings.duration);
  sleep(1);
}
```

---

## 4. CI/CD 流水线设计

```yaml
# .github/workflows/deploy.yml
name: Deploy to Production

on:
  push:
    branches: [main]
    tags:
      - 'v*'
  pull_request:
    branches: [main]

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      
      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: '20'
      
      - name: Run Go tests
        run: go test ./... -v
      
      - name: Lint frontend
        run: |
          cd frontend
          npm ci
          npm run lint
      
      - name: Build frontend
        run: npm run build

  build:
    needs: test
    runs-on: ubuntu-latest
    if: github.event_name == 'push' && (github.ref == 'refs/heads/main' || startsWith(github.ref, 'refs/tags/'))
    steps:
      - uses: actions/checkout@v4
      
      - name: Login to Container Registry
        uses: docker/login-action@v3
        with:
          registry: ${{ env.REGISTRY }}
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      
      - name: Build and push frontend
        uses: docker/build-push-action@v5
        with:
          context: ./frontend
          push: true
          tags: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}-frontend:${{ github.sha }}
      
      - name: Build and push backend
        uses: docker/build-push-action@v5
        with:
          context: ./backend
          push: true
          tags: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}-backend:${{ github.sha }}

  deploy:
    needs: build
    runs-on: ubuntu-latest
    if: startsWith(github.ref, 'refs/tags/')
    steps:
      - name: Deploy to Cloud Run
        uses: google-github-actions/deploy-cloudrun@v2
        with:
          service: sushi-aachen
          image: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}-frontend:${{ github.sha }}
          region: europe-west1
          env_vars: |
            API_URL=https://api.sushi-aachen.de
            STRIPE_KEY=${{ secrets.STRIPE_KEY }}
      
      - name: Wait for deployment
        run: sleep 30
      
      - name: Health check
        run: |
          curl -f https://sushi-aachen.de/health || exit 1
```

---

## 5. 监控告警设计

```yaml
# docker-compose.prod.yml 监控配置
version: '3.8'

services:
  frontend:
    image: ghcr.io/sushi-app/frontend:latest
    ports:
      - "3000:3000"
    environment:
      - API_URL=https://api.sushi-aachen.de
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:3000/health"]
      interval: 30s
      timeout: 10s
      retries: 3

  backend:
    image: ghcr.io/sushi-app/backend:latest
    ports:
      - "8080:8080"
    environment:
      - DB_HOST=db
      - REDIS_HOST=redis
      - STRIPE_KEY=${STRIPE_KEY}
    depends_on:
      - db
      - redis
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3

  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'

  grafana:
    image: grafana/grafana:latest
    ports:
      - "3001:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_PASSWORD}
    volumes:
      - ./grafana/provisioning:/etc/grafana/provisioning

  alertmanager:
    image: prom/alertmanager:latest
    ports:
      - "9093:9093"
    volumes:
      - ./alertmanager.yml:/etc/alertmanager/alertmanager.yml
```

---

## 6. 合规文档设计

### 6.1 隐私政策页面结构

```vue
<!-- views/PrivacyPolicyView.vue -->
<template>
  <div class="privacy-policy">
    <h1>{{ $t('privacy.title') }}</h1>
    
    <section v-for="section in sections" :key="section.id">
      <h2>{{ $t(`privacy.sections.${section.id}.title`) }}</h2>
      <div v-html="$t(`privacy.sections.${section.id}.content`)"></div>
    </section>
    
    <div class="last-updated">
      {{ $t('privacy.lastUpdated', { date: '2025-01-01' }) }}
    </div>
  </div>
</template>
```

### 6.2 Impressum 页面

```vue
<!-- views/ImpressumView.vue -->
<template>
  <div class="impressum">
    <h1>Impressum</h1>
    
    <section>
      <h2>Angaben gemäß § 5 TMG</h2>
      <p>
        Sushi Aachen GmbH<br>
        Templergraben 55<br>
        52062 Aachen<br>
        Deutschland
      </p>
    </section>
    
    <section>
      <h2>Vertreten durch</h2>
      <p>
        Geschäftsführer: [Name]<br>
        Amtsgericht Aachen<br>
        HRB: [Nummer]
      </p>
    </section>
    
    <section>
      <h2>Kontakt</h2>
      <p>
        Telefon: +49 241 XXXXXX<br>
        E-Mail: info@sushi-aachen.de
      </p>
    </section>
    
    <section>
      <h2>Verbraucherstreitbeilegung</h2>
      <p>
        Die Europäische Kommission stellt eine Plattform zur Online-Streitbeilegung (OS) bereit: 
        <a href="https://ec.europa.eu/consumers/odr" target="_blank">https://ec.europa.eu/consumers/odr</a>
      </p>
    </section>
  </div>
</template>
```
