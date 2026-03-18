package schemahook

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/hook"
	"ikuai/internal/ent/monitormetricraw"
	"time"
)

// MonitorMetricRawDataHook 为 MonitorMetricRaw 添加删除处理钩子
func MonitorMetricRawDataHook() ent.Hook {
	return hook.On(
		func(next ent.Mutator) ent.Mutator {
			return hook.MonitorMetricRawFunc(func(ctx context.Context, m *ent.MonitorMetricRawMutation) (ent.Value, error) {

				// 执行业务变更
				result, err := next.Mutate(ctx, m)
				if err != nil {
					return result, err
				}

				// 删除 24 小时前的日志
				threshold := time.Now().Truncate(24*time.Hour).AddDate(0, 0, -7)
				_, _ = m.Client().MonitorMetricRaw.Delete().
					// Where(func(s *sql.Selector) {
					// 	s.Where(sql.LT(s.C("created_at"), threshold))
					// }).
					Where(monitormetricraw.CreatedAtLT(threshold)).
					Exec(ctx)

				return result, nil
			})
		},
		ent.OpCreate,
	)
}
