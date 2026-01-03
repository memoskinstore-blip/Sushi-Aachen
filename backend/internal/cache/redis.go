package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache Redis 缓存实现
type RedisCache struct {
	client    *redis.Client
	keyPrefix string
}

// Config Redis 配置
type Config struct {
	Addr     string
	Password string
	DB       int
	KeyPrefix string
}

// NewRedisCache 创建新的 Redis 缓存实例
func NewRedisCache(cfg Config) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	
	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}
	
	return &RedisCache{
		client:    client,
		keyPrefix: cfg.KeyPrefix,
	}, nil
}

// Close 关闭 Redis 连接
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// key 构建带前缀的键
func (c *RedisCache) key(k string) string {
	return c.keyPrefix + k
}

// Get 获取缓存值
func (c *RedisCache) Get(ctx context.Context, key string) (string, error) {
	val, err := c.client.Get(ctx, c.key(key)).Result()
	if err == redis.Nil {
		return "", nil // 缓存未命中
	}
	return val, err
}

// GetJSON 获取 JSON 缓存值
func (c *RedisCache) GetJSON(ctx context.Context, key string, dest interface{}) error {
	val, err := c.Get(ctx, key)
	if err != nil {
		return err
	}
	if val == "" {
		return fmt.Errorf("cache miss")
	}
	return json.Unmarshal([]byte(val), dest)
}

// Set 设置缓存值
func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	var val string
	switch v := value.(type) {
	case string:
		val = v
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("failed to marshal value: %w", err)
		}
		val = string(b)
	}
	return c.client.Set(ctx, c.key(key), val, expiration).Err()
}

// SetJSON 设置 JSON 缓存值
func (c *RedisCache) SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}
	return c.client.Set(ctx, c.key(key), b, expiration).Err()
}

// Delete 删除缓存
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, c.key(key)).Err()
}

// DeletePattern 删除匹配模式的缓存
func (c *RedisCache) DeletePattern(ctx context.Context, pattern string) error {
	keys, err := c.client.Keys(ctx, c.key(pattern)).Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}
	return nil
}

// Exists 检查键是否存在
func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.client.Exists(ctx, c.key(key)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// Incr 递增
func (c *RedisCache) Incr(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, c.key(key)).Result()
}

// TTL 获取剩余过期时间
func (c *RedisCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.client.TTL(ctx, c.key(key)).Result()
}

// 缓存键常量
const (
	// 菜单缓存
	CacheKeyMenu = "menu:"
	
	// 产品缓存
	CacheKeyProduct = "product:"
	
	// 用户会话缓存
	CacheKeySession = "session:"
	
	// 订单缓存
	CacheKeyOrder = "order:"
	
	// 优惠券缓存
	CacheKeyCoupon = "coupon:"
	
	// 统计缓存
	CacheKeyStats = "stats:"
	
	// 默认过期时间
	MenuCacheDuration     = 5 * time.Minute
	ProductCacheDuration  = 10 * time.Minute
	SessionCacheDuration  = 24 * time.Hour
	OrderCacheDuration    = 5 * time.Minute
	CouponCacheDuration   = 1 * time.Hour
	StatsCacheDuration    = 1 * time.Minute
)

// MenuCache 菜单缓存操作
func (c *RedisCache) GetMenu(ctx context.Context) (string, error) {
	return c.Get(ctx, CacheKeyMenu+"all")
}

func (c *RedisCache) SetMenu(ctx context.Context, menu interface{}) error {
	return c.SetJSON(ctx, CacheKeyMenu+"all", menu, MenuCacheDuration)
}

func (c *RedisCache) InvalidateMenu(ctx context.Context) error {
	return c.DeletePattern(ctx, CacheKeyMenu+"*")
}

// ProductCache 产品缓存操作
func (c *RedisCache) GetProduct(ctx context.Context, id string) (string, error) {
	return c.Get(ctx, CacheKeyProduct+id)
}

func (c *RedisCache) SetProduct(ctx context.Context, id string, product interface{}) error {
	return c.SetJSON(ctx, CacheKeyProduct+id, product, ProductCacheDuration)
}

func (c *RedisCache) InvalidateProduct(ctx context.Context, id string) error {
	return c.Delete(ctx, CacheKeyProduct+id)
}

func (c *RedisCache) InvalidateAllProducts(ctx context.Context) error {
	return c.DeletePattern(ctx, CacheKeyProduct+"*")
}

// OrderCache 订单缓存操作
func (c *RedisCache) GetOrder(ctx context.Context, id string) (string, error) {
	return c.Get(ctx, CacheKeyOrder+id)
}

func (c *RedisCache) SetOrder(ctx context.Context, id string, order interface{}) error {
	return c.SetJSON(ctx, CacheKeyOrder+id, order, OrderCacheDuration)
}

func (c *RedisCache) InvalidateOrder(ctx context.Context, id string) error {
	return c.Delete(ctx, CacheKeyOrder+id)
}

// StatsCache 统计缓存操作
func (c *RedisCache) GetStats(ctx context.Context) (string, error) {
	return c.Get(ctx, CacheKeyStats+"dashboard")
}

func (c *RedisCache) SetStats(ctx context.Context, stats interface{}) error {
	return c.SetJSON(ctx, CacheKeyStats+"dashboard", stats, StatsCacheDuration)
}

func (c *RedisCache) InvalidateStats(ctx context.Context) error {
	return c.Delete(ctx, CacheKeyStats+"dashboard")
}

// CacheWithFallback 带回退的缓存获取
func (c *RedisCache) CacheWithFallback(
	ctx context.Context,
	key string,
	fallback func() (interface{}, error),
	expiration time.Duration,
) (interface{}, error) {
	// 尝试从缓存获取
	var result interface{}
	err := c.GetJSON(ctx, key, &result)
	if err == nil {
		return result, nil
	}
	
	// 缓存未命中，调用回退函数
	result, err = fallback()
	if err != nil {
		return nil, err
	}
	
	// 设置缓存
	if err := c.SetJSON(ctx, key, result, expiration); err != nil {
		// 缓存设置失败不应该影响主流程
		return result, nil
	}
	
	return result, nil
}

// Lock 分布式锁
func (c *RedisCache) Lock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return c.client.SetNX(ctx, c.key("lock:"+key), "locked", ttl).Result()
}

// Unlock 释放分布式锁
func (c *RedisCache) Unlock(ctx context.Context, key string) error {
	return c.client.Del(ctx, c.key("lock:"+key)).Err()
}
