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
	return hook.On(
		func(next ent_log.Mutator) ent_log.Mutator {
			return hook.HttpLogFunc(func(ctx context.Context, m *ent_log.HttpLogMutation) (ent_log.Value, error) {

				// 执行业务变更
				result, err := next.Mutate(ctx, m)
				if err != nil {
					return result, err
				}

				// 删除 24 小时前的日志
				threshold := time.Now().Truncate(24*time.Hour).AddDate(0, 0, -1)
				_, _ = m.Client().HttpLog.Delete().
					// Where(func(s *sql.Selector) {
					// 	s.Where(sql.LT(s.C("created_at"), threshold))
					// }).
					Where(httplog.CreatedAtLT(threshold)).
					Exec(ctx)

				return result, nil
			})
		},
		ent_log.OpCreate,
	)
}
