package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaidnsdnscache"
	"ikuai/internal/helper/ikuai"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
)

func SyncIkuaiDnsDnsCacheItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.DNSCacheItem) error {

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
		Where(ikuaidnsdnscache.DateEQ(dateTime)).
		Select(
			ikuaidnsdnscache.FieldID,
			ikuaidnsdnscache.FieldHit,
			ikuaidnsdnscache.FieldMiss,
			ikuaidnsdnscache.FieldRequest,
		).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.IkuaiDnsDnsCache.Create().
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
			err = first.Update().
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

func IncreasedIkuaiDnsDnsCacheItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.DNSCacheItem) error {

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
		Where(ikuaidnsdnscache.DateEQ(prevDay)).
		Select(
			ikuaidnsdnscache.FieldHit,
			ikuaidnsdnscache.FieldMiss,
			ikuaidnsdnscache.FieldRequest,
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
		Where(ikuaidnsdnscache.DateEQ(dateTime)).
		Select(
			ikuaidnsdnscache.FieldID,
			ikuaidnsdnscache.FieldHitDailyDelta,
			ikuaidnsdnscache.FieldMissDailyDelta,
			ikuaidnsdnscache.FieldRequestDailyDelta,
		).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaHit != first.HitDailyDelta || dailyDeltaMiss != first.MissDailyDelta || dailyDeltaRequest != first.RequestDailyDelta {
			err = first.Update().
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
