package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache 是用户只读接口的 Redis 缓存旁路层。
// 设计要点：
//   - Redis 不可用时（未启动/网络故障）所有方法静默降级，调用方回退到数据库。
//   - 启动时做一次 Ping 探活；探活失败则标记 disabled，此后直接短路为 no-op，
//     避免每次请求都去连一个不存在的 Redis 而拖慢响应（否则会卡到上下文超时）。
//   - 即使 Redis 中途宕机，单次操作也用 100ms 超时封顶，快速失败、不阻塞请求。
type Cache struct {
	rdb      *redis.Client
	disabled bool
}

// New 传入 go-redis 客户端。
// rdb 为 nil（配置未启用）或启动时 Ping 不通 => disabled，方法均等价空操作。
func New(rdb *redis.Client) *Cache {
	c := &Cache{rdb: rdb}
	if rdb == nil {
		c.disabled = true
		return c
	}
	// 启动探活：短超时，失败即降级到纯 DB 模式
	pingCtx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		c.disabled = true
	}
	return c
}

// GetJSON 尝试从 Redis 读取并反序列化到 dst。
// 返回 (命中, error)。未命中、Redis 关闭或超时均返回 (false, nil) 交给调用方降级。
func (c *Cache) GetJSON(ctx context.Context, key string, dst any) (bool, error) {
	if c.disabled || c.rdb == nil {
		return false, nil
	}
	opCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	b, err := c.rdb.Get(opCtx, key).Bytes()
	if err != nil {
		return false, nil
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return false, nil
	}
	return true, nil
}

// SetJSON 将 val 序列化后写入 Redis，带 TTL。
func (c *Cache) SetJSON(ctx context.Context, key string, val any, ttl time.Duration) {
	if c.disabled || c.rdb == nil {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	b, err := json.Marshal(val)
	if err != nil {
		return
	}
	_ = c.rdb.Set(opCtx, key, b, ttl).Err()
}

// Del 删除给定 key（用于写操作后失效缓存）。
func (c *Cache) Del(ctx context.Context, keys ...string) {
	if c.disabled || c.rdb == nil || len(keys) == 0 {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	_ = c.rdb.Del(opCtx, keys...).Err()
}

// DelPattern 按通配符批量删除（用于失效一类缓存，如 users:list:*）。
// 开发规模下 Keys 可接受；生产大 key 空间建议改用 SCAN 游标。
func (c *Cache) DelPattern(ctx context.Context, pattern string) {
	if c.disabled || c.rdb == nil {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	keys, err := c.rdb.Keys(opCtx, pattern).Result()
	if err != nil || len(keys) == 0 {
		return
	}
	_ = c.rdb.Del(opCtx, keys...).Err()
}
