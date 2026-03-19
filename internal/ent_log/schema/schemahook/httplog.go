package schemahook

import (
	"context"
	"ikuai/internal/ent_log"
	"ikuai/internal/ent_log/hook"
	"ikuai/internal/ent_log/httplog"
	"time"
)

// HttpLogDataHook 为 HttpLog 添加删除处理钩子
func HttpLogDataHook() ent_log.Hook {
	// 确保缓存已初始化
	initCleanupCache()
	// 缓存键：用于控制清理频率
	const cacheKey = "http_log_cleanup_lock"
	return hook.On(
		func(next ent_log.Mutator) ent_log.Mutator {
			return hook.HttpLogFunc(func(ctx context.Context, m *ent_log.HttpLogMutation) (ent_log.Value, error) {

				// 执行业务变更
				result, err := next.Mutate(ctx, m)
				if err != nil {
					return result, err
				}

				// 检查缓存是否命中
				if item := logCleanupCache.Get(cacheKey); item != nil {
					return result, nil
				}

				_, _, _ = cleanupSf.Do(cacheKey, func() (any, error) {
					// 检查缓存是否命中
					if item := logCleanupCache.Get(cacheKey); item != nil {
						return nil, nil
					}

					// 删除 24 小时前的日志
					threshold := time.Now().Truncate(24*time.Hour).AddDate(0, 0, -1)
					_, _ = m.Client().HttpLog.Delete().
						Where(httplog.CreatedAtLT(threshold)).
						Exec(ctx)

					// 写入缓存
					logCleanupCache.Set(cacheKey, struct{}{}, 10*time.Minute)
					return nil, nil
				})

				return result, nil
			})
		},
		ent_log.OpCreate,
	)
}
