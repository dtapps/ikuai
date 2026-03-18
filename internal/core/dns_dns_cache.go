package core

import (
	"cmp"
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/dnsdnscache"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
)

func SyncDnsDnsCacheItem(ctx context.Context, account *ent.Account, item ikuai.DNSCacheItem) error {

	// 日期
	day := cast.ToString(item.Date)

	if day == "" || day == "0" {
		return nil
	}

	dateTime := gotime.SetCurrentParse(day).Time
	currHit := item.Hit
	currMiss := item.Miss
	currRequest := item.Request

	// 查询
	first, err := account.QueryDNSDNSCaches().
		Where(dnsdnscache.DateEQ(dateTime)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建
		err = global.GvaEntDb.DnsDnsCache.Create().
			SetAccountID(account.ID).
			SetDate(dateTime).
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
		err = global.GvaEntDb.DnsDnsCache.UpdateOne(first).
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

func IncreasedDnsDnsCacheItem(ctx context.Context, account *ent.Account, item ikuai.DNSCacheItem) error {

	date := cast.ToString(item.Date)
	if date == "" || date == "0" {
		return nil
	}

	// 日期
	day := gotime.SetCurrentParse(date).Time
	currHit := item.Hit
	currMiss := item.Miss
	currRequest := item.Request

	// 查询前一天记录，计算增长
	prevDay := day.AddDate(0, 0, -1)
	var prevHit int64 = 0
	var prevMiss int64 = 0
	var prevRequest int64 = 0
	prev, err := account.QueryDNSDNSCaches().
		Where(dnsdnscache.DateEQ(prevDay)).
		Select(
			dnsdnscache.FieldHit,
			dnsdnscache.FieldMiss,
			dnsdnscache.FieldRequest,
		).
		First(ctx)
	if err == nil {
		prevHit = prev.Hit
		prevMiss = prev.Miss
		prevRequest = prev.Request
	}
	dailyDeltaHit := currHit - prevHit
	dailyDeltaMiss := currMiss - prevMiss
	dailyDeltaRequest := currRequest - prevRequest

	// 查询记录
	first, err := account.QueryDNSDNSCaches().
		Where(dnsdnscache.DateEQ(day)).
		First(ctx)
	if err == nil {

		// 更新记录
		if cmp.Compare(first.HitDailyDelta, dailyDeltaHit) == 0 &&
			cmp.Compare(first.HitAPIValue, currHit) == 0 &&
			cmp.Compare(first.MissDailyDelta, dailyDeltaMiss) == 0 &&
			cmp.Compare(first.MissAPIValue, currMiss) == 0 &&
			cmp.Compare(first.RequestDailyDelta, dailyDeltaRequest) == 0 &&
			cmp.Compare(first.RequestAPIValue, currRequest) == 0 {
			return nil
		}
		err = global.GvaEntDb.DnsDnsCache.UpdateOne(first).
			SetHitDailyDelta(dailyDeltaHit).
			SetMissDailyDelta(dailyDeltaMiss).
			SetRequestDailyDelta(dailyDeltaRequest).
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
