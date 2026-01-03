package handler

import (
	"database/sql"
	"expvar"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// Metrics 收集应用指标
type Metrics struct {
	totalRequests   uint64
	totalErrors     uint64
	responseTimes   []float64
	responseTimesMu struct {
		sync.RWMutex
	}
}

// GlobalMetrics 全局指标实例
var GlobalMetrics = &Metrics{
	responseTimes: make([]float64, 0, 1000),
}

// RequestMetricsMiddleware 请求指标中间件
func RequestMetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		// 处理请求
		c.Next()
		
		// 记录指标
		duration := time.Since(start).Seconds()
		atomic.AddUint64(&GlobalMetrics.totalRequests, 1)
		
		if c.Writer.Status() >= 400 {
			atomic.AddUint64(&GlobalMetrics.totalErrors, 1)
		}
		
		// 记录响应时间 (保留最近1000个样本)
		GlobalMetrics.responseTimesMu.Lock()
		if len(GlobalMetrics.responseTimes) >= 1000 {
			GlobalMetrics.responseTimes = GlobalMetrics.responseTimes[1:]
		}
		GlobalMetrics.responseTimes = append(GlobalMetrics.responseTimes, duration)
		GlobalMetrics.responseTimesMu.Unlock()
	}
}

// GetMetrics 返回当前指标
func (m *Metrics) GetMetrics() map[string]interface{} {
	m.responseTimesMu.RLock()
	times := make([]float64, len(m.responseTimes))
	copy(times, m.responseTimes)
	m.responseTimesMu.RUnlock()
	
	// 计算响应时间统计
	var sum, count float64
	var p50, p95, p99 float64
	for _, t := range times {
		sum += t
		count++
	}
	
	if count > 0 {
		avg := sum / count
		p50 = percentile(times, 50)
		p95 = percentile(times, 95)
		p99 = percentile(times, 99)
		
			var stats runtime.MemStats
			runtime.ReadMemStats(&stats)
			
			return map[string]interface{}{
				"total_requests":    atomic.LoadUint64(&m.totalRequests),
				"total_errors":      atomic.LoadUint64(&m.totalErrors),
				"error_rate":        float64(atomic.LoadUint64(&m.totalErrors)) / float64(atomic.LoadUint64(&m.totalRequests)),
				"avg_response_time": avg,
				"p50_response_time": p50,
				"p95_response_time": p95,
				"p99_response_time": p99,
				"goroutines":        runtime.NumGoroutine(),
				"memory_alloc":      stats.Alloc,
				"heap_alloc":        stats.HeapAlloc,
				"gc_runs":           stats.NumGC,
			}	}
	
	return map[string]interface{}{
		"total_requests": atomic.LoadUint64(&m.totalRequests),
		"total_errors":   atomic.LoadUint64(&m.totalErrors),
	}
}

// percentile 计算百分位数
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	
	// 排序
	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	
	index := int(float64(len(sorted)) * p / 100)
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	return sorted[index] * 1000 // 转换为毫秒
}

// MetricsHandler 指标端点
func MetricsHandler(c *gin.Context) {
	metrics := GlobalMetrics.GetMetrics()
	c.JSON(200, metrics)
}

// HealthCheckHandler 健康检查端点 (扩展版)
func HealthCheckHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		checks := make(map[string]interface{})
		healthy := true
		
		// 检查数据库连接
		if db != nil {
			if err := db.Ping(); err != nil {
				checks["database"] = map[string]interface{}{
					"status": "unhealthy",
					"error":  err.Error(),
				}
				healthy = false
			} else {
				checks["database"] = map[string]interface{}{
					"status": "healthy",
				}
			}
		}
		
		// 检查内存使用
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		checks["memory"] = map[string]interface{}{
			"status":      "healthy",
			"alloc_mb":    float64(m.Alloc) / 1024 / 1024,
			"heap_mb":     float64(m.HeapAlloc) / 1024 / 1024,
			"gc_fraction": m.GCCPUFraction,
		}
		
		// 检查协程数量
		goroutines := runtime.NumGoroutine()
		checks["goroutines"] = map[string]interface{}{
			"status":       "healthy",
			"count":        goroutines,
			"warning_threshold": 1000,
		}
		if goroutines > 1000 {
			checks["goroutines"].(map[string]interface{})["status"] = "warning"
		}
		
		// 应用指标
		checks["app"] = GlobalMetrics.GetMetrics()
		
		if healthy {
			c.JSON(200, gin.H{
				"status":    "healthy",
				"timestamp": time.Now().UTC().Format(time.RFC3339),
				"checks":    checks,
			})
		} else {
			c.JSON(503, gin.H{
				"status":    "unhealthy",
				"timestamp": time.Now().UTC().Format(time.RFC3339),
				"checks":    checks,
			})
		}
	}
}

// PrometheusFormatHandler Prometheus 格式指标端点
func PrometheusFormatHandler(c *gin.Context) {
	metrics := GlobalMetrics.GetMetrics()
	
	c.Header("Content-Type", "text/plain; charset=utf-8")
	
	output := `# HELP sushiapp_http_requests_total Total number of HTTP requests
# TYPE sushiapp_http_requests_total counter
sushiapp_http_requests_total{status="success"} %d
sushiapp_http_requests_total{status="error"} %d

# HELP sushiapp_http_request_duration_seconds HTTP request duration in seconds
# TYPE sushiapp_http_request_duration_seconds histogram
sushiapp_http_request_duration_seconds_bucket{le="0.1"} 0
sushiapp_http_request_duration_seconds_bucket{le="0.5"} 0
sushiapp_http_request_duration_seconds_bucket{le="1.0"} 0
sushiapp_http_request_duration_seconds_bucket{le="+Inf"} 0

# HELP sushiapp_http_request_duration_seconds_mean Mean HTTP request duration
# TYPE sushiapp_http_request_duration_seconds_mean gauge
sushiapp_http_request_duration_seconds_mean %f

# HELP sushiapp_goroutines_current Current number of goroutines
# TYPE sushiapp_goroutines_current gauge
sushiapp_goroutines_current %d

# HELP sushiapp_memory_alloc_bytes Memory currently allocated
# TYPE sushiapp_memory_alloc_bytes gauge
sushiapp_memory_alloc_bytes %d

# HELP sushiapp_error_rate Current error rate
# TYPE sushiapp_error_rate gauge
sushiapp_error_rate %f
`
	
	c.String(200, output,
		metrics["total_requests"].(uint64)-metrics["total_errors"].(uint64),
		metrics["total_errors"].(uint64),
		metrics["avg_response_time"].(float64)/1000,
		metrics["goroutines"].(int),
		metrics["memory_alloc"].(uint64),
		metrics["error_rate"].(float64),
	)
}

// ExpvarHandler expvar 端点 (Go 标准指标)
func ExpvarHandler() gin.HandlerFunc {
	expvar.Do(func(kv expvar.KeyValue) {
		// 收集标准 Go 指标
	})
	
	return func(c *gin.Context) {
		c.JSON(200, expvar.Get("memstats"))
	}
}

// AlertConfig 告警配置
type AlertConfig struct {
	ErrorRateThreshold    float64 // 错误率阈值 (例如 0.05 = 5%)
	ResponseTimeThreshold float64 // 响应时间阈值 (毫秒)
	MemoryThreshold       float64 // 内存使用阈值 (MB)
	GoroutineThreshold    int     // 协程数量阈值
}

// DefaultAlertConfig 默认告警配置
var DefaultAlertConfig = &AlertConfig{
	ErrorRateThreshold:    0.05,    // 5% 错误率告警
	ResponseTimeThreshold: 1000,    // 1秒响应时间告警
	MemoryThreshold:       500,     // 500MB 内存告警
	GoroutineThreshold:    1000,    // 1000 协程告警
}

// CheckAlerts 检查告警条件
func CheckAlerts(config *AlertConfig) []string {
	alerts := make([]string, 0)
	metrics := GlobalMetrics.GetMetrics()
	
	// 检查错误率
	errorRate := metrics["error_rate"].(float64)
	if errorRate > config.ErrorRateThreshold {
		alerts = append(alerts, fmt.Sprintf(
			"CRITICAL: Error rate is %.2f%% (threshold: %.2f%%)", 
			errorRate*100, config.ErrorRateThreshold*100))
	}
	
	// 检查响应时间
	p95 := metrics["p95_response_time"].(float64)
	if p95 > config.ResponseTimeThreshold {
		alerts = append(alerts, fmt.Sprintf(
			"WARNING: P95 response time is %.2fms (threshold: %.2fms)",
			p95, config.ResponseTimeThreshold))
	}
	
	// 检查内存
	memoryMB := metrics["memory_alloc"].(uint64) / 1024 / 1024
	if float64(memoryMB) > config.MemoryThreshold {
		alerts = append(alerts, fmt.Sprintf(
			"WARNING: Memory usage is %dMB (threshold: %.0fMB)",
			memoryMB, config.MemoryThreshold))
	}
	
	// 检查协程
	goroutines := metrics["goroutines"].(int)
	if goroutines > config.GoroutineThreshold {
		alerts = append(alerts, fmt.Sprintf(
			"WARNING: Goroutine count is %d (threshold: %d)",
			goroutines, config.GoroutineThreshold))
	}
	
	return alerts
}
