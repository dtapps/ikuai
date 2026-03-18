package core

import (
	"cmp"
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/dnsdnscachetotal"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/global"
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
		item.HitLastTime,
		item.HitLastMax,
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
		item.HitLastTime,
		item.HitLastMax,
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

	// 查询
	first, err := account.QueryDNSDNSCacheTotals().
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建
		err = global.GvaEntDb.DnsDnsCacheTotal.Create().
			SetAccountID(account.ID).
			SetHit(currHit).
			SetHitAPIValue(currHit).
			SetMiss(currMiss).
			SetMissAPIValue(currMiss).
			SetRequest(currRequest).
			SetRequestAPIValue(currRequest).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {

		// 计算增量
		deltaHit := int64(0)
		if currHit < first.HitAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaHit = currHit
		} else {
			// 正常增量
			deltaHit = currHit - first.HitAPIValue
		}
		newHit := first.Hit + deltaHit

		deltaMiss := int64(0)
		if currMiss < first.MissAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaMiss = currMiss
		} else {
			// 正常增量
			deltaMiss = currMiss - first.MissAPIValue
		}
		newMiss := first.Miss + deltaMiss

		deltaRequest := int64(0)
		if currRequest < first.RequestAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaRequest = currRequest
		} else {
			// 正常增量
			deltaRequest = currRequest - first.RequestAPIValue
		}
		newRequest := first.Request + deltaRequest

		// 更新
		if cmp.Compare(first.Hit, newHit) == 0 &&
			cmp.Compare(first.HitAPIValue, currHit) == 0 &&
			cmp.Compare(first.Miss, newMiss) == 0 &&
			cmp.Compare(first.MissAPIValue, currMiss) == 0 &&
			cmp.Compare(first.Request, newRequest) == 0 &&
			cmp.Compare(first.RequestAPIValue, currRequest) == 0 {
			return nil
		}
		err = global.GvaEntDb.DnsDnsCacheTotal.UpdateOne(first).
			SetHit(newHit).
			SetHitAPIValue(currHit).
			SetMiss(newMiss).
			SetMissAPIValue(currMiss).
			SetRequest(newRequest).
			SetRequestAPIValue(currRequest).
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
