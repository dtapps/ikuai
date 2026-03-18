package core

import (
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
	date := cast.ToString(item.Date)
	if date == "" || date == "0" {
		return nil
	}

	dateTime := gotime.SetCurrentParse(date).Time
	currHit := item.Hit
	currMiss := item.Miss
	currRequest := item.Request

	// 查询记录
	first, err := account.QueryDNSDNSCaches().
		Where(dnsdnscache.DateEQ(dateTime)).
		Select(
			dnsdnscache.FieldID,
			dnsdnscache.FieldHit,
			dnsdnscache.FieldMiss,
			dnsdnscache.FieldRequest,
		).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = global.GvaEntDb.DnsDnsCache.Create().
			SetAccountID(account.ID).
			SetDate(dateTime).
			SetHit(currHit).
			SetMiss(currMiss).
			SetRequest(currRequest).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currHit != first.Hit || currMiss != first.Miss || currRequest != first.Request {
			err = global.GvaEntDb.DnsDnsCache.UpdateOne(first).
				SetHit(currHit).
				SetMiss(currMiss).
				SetRequest(currRequest).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedDnsDnsCacheItem(ctx context.Context, account *ent.Account, item ikuai.DNSCacheItem) error {

	// 日期
	date := cast.ToString(item.Date)
	if date == "" || date == "0" {
		return nil
	}

	dateTime := gotime.SetCurrentParse(date).Time
	currHit := item.Hit
	currMiss := item.Miss
	currRequest := item.Request

	// 查询前一天记录，计算增长
	prevDay := dateTime.AddDate(0, 0, -1)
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
		Where(dnsdnscache.DateEQ(dateTime)).
		Select(
			dnsdnscache.FieldID,
			dnsdnscache.FieldHitDailyDelta,
			dnsdnscache.FieldMissDailyDelta,
			dnsdnscache.FieldRequestDailyDelta,
		).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaHit != first.HitDailyDelta || dailyDeltaMiss != first.MissDailyDelta || dailyDeltaRequest != first.RequestDailyDelta {
			err = global.GvaEntDb.DnsDnsCache.UpdateOne(first).
				SetHitDailyDelta(dailyDeltaHit).
				SetMissDailyDelta(dailyDeltaMiss).
				SetRequestDailyDelta(dailyDeltaRequest).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
