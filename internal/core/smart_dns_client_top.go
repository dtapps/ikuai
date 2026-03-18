package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"time"
)

func CalcSmartDnsClientTopAll(ctx context.Context) error {
	list, err := coreDb.SmartDnsClientTop.Query().
		All(ctx)
	if err != nil {
		return err
	}

	for _, item := range list {
		err = CalcSmartDnsClientTopItem(ctx, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func CalcSmartDnsClientTopItem(ctx context.Context, item *ent.SmartDnsClientTop) error {
	now := time.Now()

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.SmartDnsClientTop.UpdateOne(item).
			SetLastMax(item.QueryCountAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		item.ClientIP,
		monitormetricraw.MetricTypeSmartDnsClientTop,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.SmartDnsClientTop.UpdateOne(item).
		AddQueryCount(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}
