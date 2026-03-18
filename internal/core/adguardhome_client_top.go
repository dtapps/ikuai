package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"time"
)

func CalcAdGuardHomeClientTopAll(ctx context.Context) error {
	list, err := coreDb.AdGuardHomeClientTop.Query().
		All(ctx)
	if err != nil {
		return err
	}

	for _, item := range list {
		err = CalcAdGuardHomeClientTopItem(ctx, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func CalcAdGuardHomeClientTopItem(ctx context.Context, item *ent.AdGuardHomeClientTop) error {
	now := time.Now()

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.AdGuardHomeClientTop.UpdateOne(item).
			SetLastMax(item.CountAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		item.ClientIP,
		monitormetricraw.MetricTypeAdGuardHomeClientTop,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.AdGuardHomeClientTop.UpdateOne(item).
		AddCount(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}
