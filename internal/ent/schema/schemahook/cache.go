package schemahook

import (
	"log/slog"
	"sync"
	"time"

	"github.com/jellydator/ttlcache/v3"
	"golang.org/x/sync/singleflight"
)

// 全局缓存实例：用于控制清理频率
// Key: "cleanup_lock", Value: bool (占位符)
var (
	logCleanupCache *ttlcache.Cache[string, struct{}]
	cleanupSf       singleflight.Group
	cacheOnce       sync.Once
)

// initCleanupCache 初始化全局缓存 (只执行一次)
func initCleanupCache() {
	cacheOnce.Do(func() {
		logCleanupCache = ttlcache.New(
			// 设置 TTL 为 30 分钟
			ttlcache.WithTTL[string, struct{}](30*time.Minute),
			// 命中不续期，严格保证 30 分钟只能跑一次
			ttlcache.WithDisableTouchOnHit[string, struct{}](),
		)
		// 启动后台清理协程
		go logCleanupCache.Start()

		slog.Info("HTTP Log cleanup cache initialized (TTL: 30m)")
	})
}
