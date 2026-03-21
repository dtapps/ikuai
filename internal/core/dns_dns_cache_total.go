package core

import (
	"context"
	"fmt"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
)

func CalcIkuaiDnsDnsCacheTotalAll(ctx context.Context) error {
	list, err := coreDb.IkuaiDnsDnsCacheTotal.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcIkuaiDnsDnsCacheTotalItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcIkuaiDnsDnsCacheTotalItem(ctx context.Context, item *ent.IkuaiDnsDnsCacheTotal) error {
	now := time.Now()

	identifier := fmt.Sprintf("%d", item.AccountID)
	metricType := monitormetricraw.MetricTypeIkuaiDnsDnsCacheTotal

	// 初始化
	if item.HitLastTime.IsZero() || item.MissLastTime.IsZero() || item.RequestLastTime.IsZero() {
		return coreDb.IkuaiDnsDnsCacheTotal.UpdateOne(item).
			SetHit(item.HitAPIValue).
			SetHitLastMax(item.HitAPIValue).
			SetHitLastTime(now).
			SetMiss(item.MissAPIValue).
			SetMissLastMax(item.MissAPIValue).
			SetMissLastTime(now).
			SetRequest(item.RequestAPIValue).
			SetRequestLastMax(item.RequestAPIValue).
			SetRequestLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	hitDelta, hitNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeHit,
		item.HitLastTime,
		item.HitLastMax,
	)
	if err != nil {
		return err
	}
	missDelta, missNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeMiss,
		item.MissLastTime,
		item.MissLastMax,
	)
	if err != nil {
		return err
	}
	requestDelta, requestNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeRequest,
		item.RequestLastTime,
		item.RequestLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.IkuaiDnsDnsCacheTotal.UpdateOne(item).
		AddHit(hitDelta).
		SetHitLastMax(hitNewMax).
		SetHitLastTime(now).
		AddMiss(missDelta).
		SetMissLastMax(missNewMax).
		SetMissLastTime(now).
		AddRequest(requestDelta).
		SetRequestLastMax(requestNewMax).
		SetRequestLastTime(now).
		Exec(ctx)
}

func SyncIkuaiDnsDnsCacheTotalItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.DNSCacheItem) error {

	// 日期
	date := cast.ToString(item.Date)
	if date != "0" && date != "" {
		return nil
	}

	currHit := item.Hit
	currMiss := item.Miss
	currRequest := item.Request

	identifier := fmt.Sprintf("%d", account.ID)
	metricType := monitormetricraw.MetricTypeIkuaiDnsDnsCacheTotal

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeHit).
		SetIdentifier(identifier).
		SetValue(float64(currHit)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeMiss).
		SetIdentifier(identifier).
		SetValue(float64(currMiss)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeRequest).
		SetIdentifier(identifier).
		SetValue(float64(currRequest)).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryDNSDNSCacheTotals().
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.IkuaiDnsDnsCacheTotal.Create().
			SetAccountID(account.ID).
			SetHitAPIValue(currHit).
			SetMissAPIValue(currMiss).
			SetRequestAPIValue(currRequest).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currHit != first.HitAPIValue || currMiss != first.MissAPIValue || currRequest != first.RequestAPIValue {
			err = first.Update().
				SetHitAPIValue(currHit).
				SetMissAPIValue(currMiss).
				SetRequestAPIValue(currRequest).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
