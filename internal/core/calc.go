package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"log/slog"
	"time"

	"go.dtapp.net/library/utils/gotime"
)

// CalcJob 计算所有指标
func CalcJob(ctx context.Context) {
	allAdGuardHomeClientTop, err := coreDb.AdGuardHomeClientTop.Query().
		All(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "查询全部 AdGuardHomeClientTop 失败",
			slog.Any("err", err),
		)
		return
	}
	for _, item := range allAdGuardHomeClientTop {
		err = CalcAdGuardHomeClientTop(ctx, item)
		if err != nil {
			slog.ErrorContext(ctx, "计算 AdGuardHomeClientTop 失败",
				slog.Any("err", err),
			)
		}
	}

	allAdGuardHomeDnsQuery, err := coreDb.AdGuardHomeDnsQuery.Query().
		All(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "查询全部 AdGuardHomeDnsQuery 失败",
			slog.Any("err", err),
		)
		return
	}
	for _, item := range allAdGuardHomeDnsQuery {
		err = CalcAdGuardHomeDnsQuery(ctx, item)
		if err != nil {
			slog.ErrorContext(ctx, "计算 AdGuardHomeDnsQuery 失败",
				slog.Any("err", err),
			)
		}
	}

	allAdGuardHomeDomainTop, err := coreDb.AdGuardHomeDomainTop.Query().
		All(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "查询全部 AdGuardHomeDomainTop 失败",
			slog.Any("err", err),
		)
		return
	}
	for _, item := range allAdGuardHomeDomainTop {
		err = CalcAdGuardHomeDomainTop(ctx, item)
		if err != nil {
			slog.ErrorContext(ctx, "计算 AdGuardHomeDomainTop 失败",
				slog.Any("err", err),
			)
		}
	}

	allSmartDnsClientTop, err := coreDb.SmartDnsClientTop.Query().
		All(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "查询全部 SmartDnsClientTop 失败",
			slog.Any("err", err),
		)
		return
	}
	for _, item := range allSmartDnsClientTop {
		err = CalcSmartDnsClientTop(ctx, item)
		if err != nil {
			slog.ErrorContext(ctx, "计算 SmartDnsClientTop 失败",
				slog.Any("err", err),
			)
		}
	}

	allSmartDnsDnsQuery, err := coreDb.SmartDnsDnsQuery.Query().
		All(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "查询全部 SmartDnsDnsQuery 失败",
			slog.Any("err", err),
		)
		return
	}
	for _, item := range allSmartDnsDnsQuery {
		err = CalcSmartDnsDnsQuery(ctx, item)
		if err != nil {
			slog.ErrorContext(ctx, "计算 SmartDnsDnsQuery 失败",
				slog.Any("err", err),
			)
		}
	}

	allSmartDnsDomainTop, err := coreDb.SmartDnsDomainTop.Query().
		All(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "查询全部 SmartDnsDomainTop 失败",
			slog.Any("err", err),
		)
		return
	}
	for _, item := range allSmartDnsDomainTop {
		err = CalcSmartDnsDomainTop(ctx, item)
		if err != nil {
			slog.ErrorContext(ctx, "计算 SmartDnsDomainTop 失败",
				slog.Any("err", err),
			)
		}
	}
	return
}

func CalcDeltaFromRaw(ctx context.Context, identifier string, metricType monitormetricraw.MetricType, lastTime time.Time, lastMax int64) (delta int64, newMax int64, err error) {

	rows, err := coreDb.MonitorMetricRaw.Query().
		Where(
			monitormetricraw.IdentifierEQ(identifier),
			monitormetricraw.MetricTypeEQ(metricType),
			monitormetricraw.TimeGT(lastTime),
		).
		Order(ent.Asc(monitormetricraw.FieldTime)).
		All(ctx)
	if err != nil {
		return 0, lastMax, err
	}

	newMax = lastMax

	for _, r := range rows {
		if r.Value > newMax {
			delta += r.Value - newMax
			newMax = r.Value
		}
	}

	return
}

func CalcAdGuardHomeClientTop(ctx context.Context, item *ent.AdGuardHomeClientTop) error {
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

func CalcAdGuardHomeDnsQuery(ctx context.Context, item *ent.AdGuardHomeDnsQuery) error {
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

func CalcAdGuardHomeDomainTop(ctx context.Context, item *ent.AdGuardHomeDomainTop) error {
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

func CalcSmartDnsClientTop(ctx context.Context, item *ent.SmartDnsClientTop) error {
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

func CalcSmartDnsDnsQuery(ctx context.Context, item *ent.SmartDnsDnsQuery) error {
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

func CalcSmartDnsDomainTop(ctx context.Context, item *ent.SmartDnsDomainTop) error {
	now := time.Now()

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.SmartDnsDomainTop.UpdateOne(item).
			SetLastMax(item.QueryCountAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		item.Domain,
		monitormetricraw.MetricTypeSmartDnsDomainTop,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.SmartDnsDomainTop.UpdateOne(item).
		AddQueryCount(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}
