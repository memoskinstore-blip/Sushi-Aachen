package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"sushi-backend/internal/handler"
	"sushi-backend/internal/repository"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/joho/godotenv"
)

func main() {
	// 加载 .env 文件
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	// 设置 Gin 模式为生产模式
	gin.SetMode(gin.ReleaseMode)

	// 初始化数据库
	db, err := initDatabase()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// 初始化仓储
	userRepo := repository.NewUserRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	productRepo := repository.NewProductRepository(db)
	adminRepo := repository.NewAdminRepository(db)
	couponRepo := repository.NewCouponRepository(db)
	groupBuyRepo := repository.NewGroupBuyRepository(db)
	pushRepo := repository.NewPushRepository(db)
	paymentMethodRepo := repository.NewPaymentMethodRepository(db)

	// 初始化表
	if err := orderRepo.InitDB(); err != nil {
		log.Fatalf("Failed to initialize tables: %v", err)
	}
	if err := productRepo.InitDB(); err != nil {
		log.Fatalf("Failed to initialize product table: %v", err)
	}
	if err := paymentMethodRepo.InitDB(); err != nil {
		log.Fatalf("Failed to initialize payment method table: %v", err)
	}

	// 初始化处理器
	authHandler := handler.NewAuthHandler(userRepo)
	menuHandler := handler.NewMenuHandler(productRepo)
	orderHandler := handler.NewOrderHandler(orderRepo, productRepo)
	paymentHandler := handler.NewPaymentHandler(orderRepo, paymentMethodRepo)

	// Admin 处理器
	adminHandler := handler.NewAdminHandler(adminRepo, os.Getenv("JWT_SECRET"))
	adminProductHandler := handler.NewAdminProductHandler(productRepo)
	adminOrderHandler := handler.NewAdminOrderHandler(orderRepo, productRepo)
	couponHandler := handler.NewCouponHandler(couponRepo, orderRepo, productRepo)
	groupBuyHandler := handler.NewGroupBuyHandler(groupBuyRepo, orderRepo, productRepo, couponRepo)
	pushHandler := handler.NewPushHandler(pushRepo)

	// Seckill 处理器
	seckillHandler := handler.NewSeckillHandler(productRepo)

	// Payment Method 处理器
	paymentMethodHandler := handler.NewPaymentMethodHandler(paymentMethodRepo)

	// 创建 Gin 路由
	r := gin.New()

	// 生产环境中间件
	r.Use(gin.Recovery())
	r.Use(requestLogger())

	// 安全头中间件
	r.Use(securityHeaders())

	// 健康检查端点 (在最外层，不受认证限制)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"version":   "1.0.0",
		})
	})

	// 配置 CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{
		"http://localhost:5173",
		"http://localhost:5175",
		"http://localhost:5178",
		"http://localhost:3000",
		"http://127.0.0.1:5173",
		"http://127.0.0.1:5175",
		"http://127.0.0.1:5178",
		"https://sushi-aachen.de",
		"http://192.168.2.45:5173",
		"http://192.168.2.45:5175",
	}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization", "Stripe-Signature", "X-Requested-With"}
	config.AllowCredentials = true
	config.MaxAge = 12 * time.Hour
	r.Use(cors.New(config))

	// 公开端点
	r.GET("/api/payment/config", paymentHandler.GetPaymentConfig)
	r.GET("/api/payment/qrcode/:code", paymentHandler.GetPaymentQRCode)
	r.GET("/api/payment/methods", paymentMethodHandler.GetPublicMethods)
	r.POST("/api/payment/wechat/webhook", paymentHandler.WeChatWebhook)
	r.POST("/api/payment/alipay/webhook", paymentHandler.AlipayWebhook)

	// Admin 路由组 (独立的认证)
	adminAPI := r.Group("/api/admin")
	{
		adminAPI.POST("/login", adminHandler.Login)

		// Admin 认证中间件
		adminAuth := adminAPI.Use(handler.AdminAuthMiddleware(os.Getenv("JWT_SECRET")))
		{
			// Admin 概览
			adminAuth.GET("/stats", adminOrderHandler.GetStats)

			// 商品管理
			adminAuth.GET("/products", adminProductHandler.List)
			adminAuth.GET("/products/stats", adminProductHandler.GetStats)
			adminAuth.POST("/product", adminProductHandler.Create)
			adminAuth.GET("/product/:id", adminProductHandler.Get)
			adminAuth.PUT("/product/:id", adminProductHandler.Update)
			adminAuth.DELETE("/product/:id", adminProductHandler.Delete)
			adminAuth.POST("/product/:id/activity", adminProductHandler.SetActivity)

			// 订单管理
			adminAuth.GET("/orders", adminOrderHandler.List)
			adminAuth.GET("/orders/stats", adminOrderHandler.GetStats)
			adminAuth.GET("/order/:id", adminOrderHandler.Get)
			adminAuth.PUT("/order/:id/status", adminOrderHandler.UpdateStatus)
			adminAuth.POST("/order/:id/cancel", adminOrderHandler.CancelOrder)

			// 优惠券管理
			adminAuth.POST("/coupon", couponHandler.Create)
			adminAuth.GET("/coupons", couponHandler.List)
			adminAuth.PUT("/coupon/:id/deactivate", couponHandler.Deactivate)

			// 支付方式管理
			adminAuth.GET("/payment-methods", paymentMethodHandler.List)
			adminAuth.GET("/payment-methods/:id", paymentMethodHandler.Get)
			adminAuth.POST("/payment-methods", paymentMethodHandler.Create)
			adminAuth.PUT("/payment-methods/:id", paymentMethodHandler.Update)
			adminAuth.PATCH("/payment-methods/:id/toggle", paymentMethodHandler.Toggle)
			adminAuth.DELETE("/payment-methods/:id", paymentMethodHandler.Delete)
			adminAuth.PUT("/payment-methods/reorder", paymentMethodHandler.Reorder)
		}
	}

	// 用户 API 路由组
	api := r.Group("/api")
	{
		// --- 公开路由 ---
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// 菜单和商品公开访问
		api.GET("/menu", menuHandler.GetMenu)
		api.GET("/product/:id", menuHandler.GetProduct)

		// 秒杀活动公开访问
		api.GET("/seckill/list", seckillHandler.List)
		api.GET("/seckill/product/:id", seckillHandler.Get)
		api.GET("/seckill/countdown", seckillHandler.GetCountdown)

		// 受保护路由组 (需要认证) - 使用 api.Group 继承公开路由组
		protected := api.Group("")
		protected.Use(handler.AuthMiddleware())
	{
		protected.GET("/auth/me", authHandler.Me)

		// 订单路由
		protected.POST("/order", orderHandler.Create)
		protected.GET("/orders", orderHandler.List)
		protected.GET("/order/:id", orderHandler.Get)
		protected.POST("/order/:id/confirm", orderHandler.Confirm)

		// 支付路由
			protected.POST("/payment/initialize", paymentHandler.Initialize)
			protected.GET("/payment/paypal/callback", paymentHandler.PayPalCallback)
			protected.POST("/payment/paypal/confirm", paymentHandler.ConfirmPayPalPayment)
			protected.GET("/payment/status/:order_id", paymentHandler.VerifyPaymentStatus)
			protected.POST("/payment/cancel", paymentHandler.CancelPayment)

			// 优惠券路由
			protected.POST("/coupon/validate", couponHandler.Validate)
			protected.POST("/coupon/apply", couponHandler.Apply)
			protected.GET("/coupons/available", couponHandler.Available)

			// 拼团路由
			protected.POST("/group/create", groupBuyHandler.Create)
			protected.POST("/group/join/:code", groupBuyHandler.Join)
			protected.GET("/group/:code", groupBuyHandler.Get)
			protected.GET("/group/my", groupBuyHandler.GetMy)
			protected.GET("/group/stats", groupBuyHandler.GetStats)

			// 秒杀库存管理路由
			protected.POST("/seckill/validate", seckillHandler.ValidateStock)
			protected.POST("/seckill/deduct", seckillHandler.DeductStock)
			protected.POST("/seckill/restore", seckillHandler.RestoreStock)

			// 推送路由
			protected.POST("/push/subscribe", pushHandler.Subscribe)
			protected.POST("/push/unsubscribe", pushHandler.Unsubscribe)
			protected.GET("/push/status", pushHandler.GetStatus)
		}
	}

	// 公开的拼团加入页面
	r.GET("/group/join/:code", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Group buy join page - redirect to app",
			"code":    c.Param("code"),
		})
	})

	// 启动服务器
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server starting on port %s...", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// initDatabase 初始化数据库连接
func initDatabase() (*sql.DB, error) {
	// 优先使用 Railway 的 DATABASE_URL 格式
	// 格式: postgres://username:password@host:port/database?sslmode=prefer
	databaseUrl := os.Getenv("DATABASE_URL")
	
	var dsn string
	
	if databaseUrl != "" {
		// 使用 Railway 的 DATABASE_URL
		dsn = databaseUrl
		// 确保启用SSL（Railway要求）
		if !strings.Contains(dsn, "sslmode") {
			if strings.Contains(dsn, "?") {
				dsn = dsn + "&sslmode=prefer"
			} else {
				dsn = dsn + "?sslmode=prefer"
			}
		}
		log.Println("Using DATABASE_URL for database connection")
	} else {
		// 从单独的环境变量获取（本地开发）
		host := os.Getenv("DB_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("DB_PORT")
		if port == "" {
			port = "5432"
		}
		user := os.Getenv("DB_USER")
		if user == "" {
			user = "postgres"
		}
		password := os.Getenv("DB_PASSWORD")
		if password == "" {
			password = "password"
		}
		dbname := os.Getenv("DB_NAME")
		if dbname == "" {
			dbname = "sushi"
		}

		dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			host, port, user, password, dbname)
		log.Println("Using individual DB_* environment variables")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// 配置连接池 (性能优化)
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * 60) // 5分钟

	return db, nil
}

// securityHeaders 安全头中间件
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// HSTS - 强制 HTTPS (生产环境启用)
		if os.Getenv("ENVIRONMENT") == "production" {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		}

		// CSP - 内容安全策略
		c.Header("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' 'unsafe-inline' 'unsafe-eval' https://js.stripe.com; "+
				"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; "+
				"font-src 'self' https://fonts.gstatic.com; "+
				"img-src 'self' data: https:; "+
				"connect-src 'self' https://api.stripe.com https://api.sushi-aachen.de; "+
				"frame-src https://js.stripe.com; "+
				"worker-src 'self'")

		// X-Content-Type-Options
		c.Header("X-Content-Type-Options", "nosniff")

		// X-Frame-Options
		c.Header("X-Frame-Options", "DENY")

		// X-XSS-Protection
		c.Header("X-XSS-Protection", "1; mode=block")

		// Referrer-Policy
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// Permissions-Policy
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		c.Next()
	}
}

// requestLogger 请求日志中间件
func requestLogger() gin.HandlerFunc {
	return gin.LoggerWithConfig(gin.LoggerConfig{
		SkipPaths: []string{"/health"},
	})
}
