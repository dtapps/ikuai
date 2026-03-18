package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"time"

	"go.dtapp.net/library/utils/gotime"
)

func CalcSmartDnsDnsQueryAll(ctx context.Context) error {
	list, err := coreDb.SmartDnsDnsQuery.Query().
		All(ctx)
	if err != nil {
		return err
	}

	for _, item := range list {
		err = CalcSmartDnsDnsQueryItem(ctx, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func CalcSmartDnsDnsQueryItem(ctx context.Context, item *ent.SmartDnsDnsQuery) error {
	now := time.Now()

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.SmartDnsDnsQuery.UpdateOne(item).
			SetLastMax(item.QueryCountAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		gotime.SetCurrent(item.Date).Format(),
		monitormetricraw.MetricTypeSmartDnsDnsQuery,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.SmartDnsDnsQuery.UpdateOne(item).
		AddQueryCount(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}
