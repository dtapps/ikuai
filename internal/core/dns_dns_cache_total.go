package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/dnsdnscachetotal"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
)

func CalcDnsDnsCacheTotalAll(ctx context.Context) error {
	list, err := coreDb.DnsDnsCacheTotal.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcDnsDnsCacheTotalItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcDnsDnsCacheTotalItem(ctx context.Context, item *ent.DnsDnsCacheTotal) error {
	now := time.Now()

	// 初始化
	if item.HitLastTime.IsZero() || item.MissLastTime.IsZero() || item.RequestLastTime.IsZero() {
		return coreDb.DnsDnsCacheTotal.UpdateOne(item).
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
		dnsdnscachetotal.FieldHit,
		monitormetricraw.MetricTypeDnsDnsCacheTotal,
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
		dnsdnscachetotal.FieldMiss,
		monitormetricraw.MetricTypeDnsDnsCacheTotal,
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
		dnsdnscachetotal.FieldRequest,
		monitormetricraw.MetricTypeDnsDnsCacheTotal,
		monitormetricraw.SubTypeRequest,
		item.RequestLastTime,
		item.RequestLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.DnsDnsCacheTotal.UpdateOne(item).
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

func SyncDnsDnsCacheTotalItem(ctx context.Context, account *ent.Account, item ikuai.DNSCacheItem) error {

	// 日期
	date := cast.ToString(item.Date)
	if date != "0" && date != "" {
		return nil
	}

	currHit := item.Hit
	currMiss := item.Miss
	currRequest := item.Request

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeDnsDnsCacheTotal).
		SetSubType(monitormetricraw.SubTypeHit).
		SetIdentifier(dnsdnscachetotal.FieldHit).
		SetValue(currHit).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeDnsDnsCacheTotal).
		SetSubType(monitormetricraw.SubTypeMiss).
		SetIdentifier(dnsdnscachetotal.FieldMiss).
		SetValue(currHit).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeDnsDnsCacheTotal).
		SetSubType(monitormetricraw.SubTypeRequest).
		SetIdentifier(dnsdnscachetotal.FieldRequest).
		SetValue(currHit).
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
		err = coreDb.DnsDnsCacheTotal.Create().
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
		// if currHit != first.HitAPIValue || currMiss != first.MissAPIValue || currRequest != first.RequestAPIValue {
		err = coreDb.DnsDnsCacheTotal.UpdateOne(first).
			SetHitAPIValue(currHit).
			SetMissAPIValue(currMiss).
			SetRequestAPIValue(currRequest).
			Exec(ctx)
		if err != nil {
			return err
		}
		// }
	}

	return nil
}
