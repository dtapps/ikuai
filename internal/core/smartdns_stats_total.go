package core

import (
	"context"
	"fmt"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/helper/smartdns"
	"time"
)

func CalcSmartDnsStatsTotalAll(ctx context.Context) error {
	list, err := coreDb.SmartDnsStatsTotal.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcSmartDnsStatsTotalItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcSmartDnsStatsTotalItem(ctx context.Context, item *ent.SmartDnsStatsTotal) error {
	now := time.Now()

	identifier := fmt.Sprintf("%d", item.AccountID)
	metricType := monitormetricraw.MetricTypeSmartDnsStatsTotal

	// 初始化
	if item.TotalQueryCountLastTime.IsZero() || item.BlockQueryCountLastTime.IsZero() || item.CacheHitRateLastTime.IsZero() || item.CacheNumberLastTime.IsZero() || item.CacheMemorySizeLastTime.IsZero() || item.AvgQueryTimeLastTime.IsZero() {
		return coreDb.SmartDnsStatsTotal.UpdateOne(item).
			SetTotalQueryCount(item.TotalQueryCountAPIValue).
			SetTotalQueryCountLastMax(item.TotalQueryCountAPIValue).
			SetTotalQueryCountLastTime(now).
			SetBlockQueryCount(item.BlockQueryCountAPIValue).
			SetBlockQueryCountLastMax(item.BlockQueryCountAPIValue).
			SetBlockQueryCountLastTime(now).
			SetCacheHitRate(item.CacheHitRateAPIValue).
			SetCacheHitRateLastMax(item.CacheHitRateAPIValue).
			SetCacheHitRateLastTime(now).
			SetCacheNumber(item.CacheNumberAPIValue).
			SetCacheNumberLastMax(item.CacheNumberAPIValue).
			SetCacheNumberLastTime(now).
			SetCacheMemorySize(item.CacheMemorySizeAPIValue).
			SetCacheMemorySizeLastMax(item.CacheMemorySizeAPIValue).
			SetCacheMemorySizeLastTime(now).
			SetAvgQueryTime(item.AvgQueryTimeAPIValue).
			SetAvgQueryTimeLastMax(item.AvgQueryTimeAPIValue).
			SetAvgQueryTimeLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	totalQueryCountDelta, totalQueryCountNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTotalQueryCount,
		item.TotalQueryCountLastTime,
		item.TotalQueryCountLastMax,
	)
	if err != nil {
		return err
	}
	blockQueryCountDelta, blockQueryCountNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeBlockQueryCount,
		item.BlockQueryCountLastTime,
		item.BlockQueryCountLastMax,
	)
	if err != nil {
		return err
	}
	cacheHitRateDelta, cacheHitRateNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeCacheHitRate,
		item.CacheHitRateLastTime,
		item.CacheHitRateLastMax,
	)
	if err != nil {
		return err
	}
	cacheNumberDelta, cacheNumberNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeCacheNumber,
		item.CacheNumberLastTime,
		item.CacheNumberLastMax,
	)
	if err != nil {
		return err
	}
	cacheMemorySizeDelta, cacheMemorySizeNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeCacheMemorySize,
		item.CacheMemorySizeLastTime,
		item.CacheMemorySizeLastMax,
	)
	if err != nil {
		return err
	}
	avgQueryTimeDelta, avgQueryTimeNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeAvgQueryTime,
		item.AvgQueryTimeLastTime,
		item.AvgQueryTimeLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.SmartDnsStatsTotal.UpdateOne(item).
		AddTotalQueryCount(totalQueryCountDelta).
		SetTotalQueryCountLastMax(totalQueryCountNewMax).
		SetTotalQueryCountLastTime(now).
		AddBlockQueryCount(blockQueryCountDelta).
		SetBlockQueryCountLastMax(blockQueryCountNewMax).
		SetBlockQueryCountLastTime(now).
		AddCacheHitRate(cacheHitRateDelta).
		SetCacheHitRateLastMax(cacheHitRateNewMax).
		SetCacheHitRateLastTime(now).
		AddCacheNumber(cacheNumberDelta).
		SetCacheNumberLastMax(cacheNumberNewMax).
		SetCacheNumberLastTime(now).
		AddCacheMemorySize(cacheMemorySizeDelta).
		SetCacheMemorySizeLastMax(cacheMemorySizeNewMax).
		SetCacheMemorySizeLastTime(now).
		AddAvgQueryTime(avgQueryTimeDelta).
		SetAvgQueryTimeLastMax(avgQueryTimeNewMax).
		SetAvgQueryTimeLastTime(now).
		Exec(ctx)
}

func SyncSmartDnsStatsTotalItem(ctx context.Context, account *ent.SmartDnsAccount, item *smartdns.MetricsMessage) error {

	currTotalQueryCount := item.TotalQueryCount
	currBlockQueryCount := item.BlockQueryCount
	currCacheHitRate := item.CacheHitRate
	currCacheNumber := item.CacheNumber
	currCacheMemorySize := item.CacheMemorySize
	currAvgQueryTime := item.AvgQueryTime

	identifier := fmt.Sprintf("%d", account.ID)
	metricType := monitormetricraw.MetricTypeSmartDnsStatsTotal

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTotalQueryCount).
		SetIdentifier(identifier).
		SetValue(float64(currTotalQueryCount)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeBlockQueryCount).
		SetIdentifier(identifier).
		SetValue(float64(currBlockQueryCount)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeCacheHitRate).
		SetIdentifier(identifier).
		SetValue(currCacheHitRate).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeCacheNumber).
		SetIdentifier(identifier).
		SetValue(float64(currCacheNumber)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeCacheMemorySize).
		SetIdentifier(identifier).
		SetValue(float64(currCacheMemorySize)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeAvgQueryTime).
		SetIdentifier(identifier).
		SetValue(currAvgQueryTime).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryStatsTotal().
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.SmartDnsStatsTotal.Create().
			SetAccountID(account.ID).
			SetTotalQueryCountAPIValue(currTotalQueryCount).
			SetBlockQueryCountAPIValue(currBlockQueryCount).
			SetCacheHitRateAPIValue(currCacheHitRate).
			SetCacheNumberAPIValue(currCacheNumber).
			SetCacheMemorySizeAPIValue(currCacheMemorySize).
			SetAvgQueryTimeAPIValue(currAvgQueryTime).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currTotalQueryCount != first.TotalQueryCountAPIValue || currBlockQueryCount != first.BlockQueryCountAPIValue || currCacheHitRate != first.CacheHitRateAPIValue || currCacheNumber != first.CacheNumberAPIValue || currCacheMemorySize != first.CacheMemorySizeAPIValue || currAvgQueryTime != first.AvgQueryTimeAPIValue {
			err = first.Update().
				SetTotalQueryCountAPIValue(currTotalQueryCount).
				SetBlockQueryCountAPIValue(currBlockQueryCount).
				SetCacheHitRateAPIValue(currCacheHitRate).
				SetCacheNumberAPIValue(currCacheNumber).
				SetCacheMemorySizeAPIValue(currCacheMemorySize).
				SetAvgQueryTimeAPIValue(currAvgQueryTime).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
