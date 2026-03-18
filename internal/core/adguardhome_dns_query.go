package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"time"

	"go.dtapp.net/library/utils/gotime"
)

func CalcAdGuardHomeDnsQueryAll(ctx context.Context) error {
	list, err := coreDb.AdGuardHomeDnsQuery.Query().
		All(ctx)
	if err != nil {
		return err
	}

	for _, item := range list {
		err = CalcAdGuardHomeDnsQueryItem(ctx, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func CalcAdGuardHomeDnsQueryItem(ctx context.Context, item *ent.AdGuardHomeDnsQuery) error {
	now := time.Now()

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.AdGuardHomeDnsQuery.UpdateOne(item).
			SetLastMax(item.CountAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		gotime.SetCurrent(item.Date).Format(),
		monitormetricraw.MetricTypeAdGuardHomeDnsQuery,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.AdGuardHomeDnsQuery.UpdateOne(item).
		AddCount(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}
