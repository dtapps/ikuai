package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"time"
)

func CalcAdGuardHomeDomainTopAll(ctx context.Context) error {
	list, err := coreDb.AdGuardHomeDomainTop.Query().
		All(ctx)
	if err != nil {
		return err
	}

	for _, item := range list {
		err = CalcAdGuardHomeDomainTopItem(ctx, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func CalcAdGuardHomeDomainTopItem(ctx context.Context, item *ent.AdGuardHomeDomainTop) error {
	now := time.Now()

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.AdGuardHomeDomainTop.UpdateOne(item).
			SetLastMax(item.CountAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		item.Domain,
		monitormetricraw.MetricTypeAdGuardHomeDomainTop,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.AdGuardHomeDomainTop.UpdateOne(item).
		AddCount(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}
