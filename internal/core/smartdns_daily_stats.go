package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/smartdnsdailystats"
	"ikuai/internal/helper/smartdns"

	"go.dtapp.net/library/utils/gotime"
)

func SyncSmartDnsDailyStatsItem(ctx context.Context, account *ent.SmartDnsAccount, item smartdns.DailyQueryCountItem) error {

	// 日期
	day := gotime.SetCurrentParse(item.Day).Time
	currQueryCount := item.QueryCount

	// 查询记录
	first, err := account.QueryDailyStats().
		Where(smartdnsdailystats.DateEQ(day)).
		Select(
			smartdnsdailystats.FieldID,
			smartdnsdailystats.FieldQueryCount,
		).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.SmartDnsDailyStats.Create().
			SetAccountID(account.ID).
			SetDate(day).
			SetQueryCount(currQueryCount).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currQueryCount != first.QueryCount {
			err = first.Update().
				SetQueryCount(currQueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedSmartDnsDailyStatsItem(ctx context.Context, account *ent.SmartDnsAccount, item smartdns.DailyQueryCountItem) error {

	// 日期
	date := gotime.SetCurrentParse(item.Day).Time
	currQueryCount := item.QueryCount

	// 查询前一天记录，计算增长
	prevDay := date.AddDate(0, 0, -1)
	var prevQueryCount int64 = 0
	prev, err := account.QueryDailyStats().
		Where(smartdnsdailystats.DateEQ(prevDay)).
		Select(
			smartdnsdailystats.FieldID,
			smartdnsdailystats.FieldQueryCount,
		).
		First(ctx)
	if err == nil {
		prevQueryCount = prev.QueryCount
	}
	dailyDeltaQueryCount := currQueryCount - prevQueryCount

	// 查询记录
	first, err := account.QueryDailyStats().
		Where(smartdnsdailystats.DateEQ(date)).
		Select(
			smartdnsdailystats.FieldID,
			smartdnsdailystats.FieldQueryCountDailyDelta,
		).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaQueryCount != first.QueryCountDailyDelta {
			err = first.Update().
				SetQueryCountDailyDelta(dailyDeltaQueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
