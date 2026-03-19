package schemahook

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/hook"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/ent_log"
	"time"
)

// MonitorMetricRawDataHook 为 MonitorMetricRaw 添加删除处理钩子
func MonitorMetricRawDataHook() ent.Hook {
	// 确保缓存已初始化
	initCleanupCache()
	// 缓存键：用于控制清理频率
	const cacheKey = "monitor_metric_raw_cleanup_lock"
	return hook.On(
		func(next ent.Mutator) ent.Mutator {
			return hook.MonitorMetricRawFunc(func(ctx context.Context, m *ent.MonitorMetricRawMutation) (ent.Value, error) {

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

					// 删除 7 天前的日志
					threshold := time.Now().Truncate(24*time.Hour).AddDate(0, 0, -7)
					_, _ = m.Client().MonitorMetricRaw.Delete().
						Where(monitormetricraw.CreatedAtLT(threshold)).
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
