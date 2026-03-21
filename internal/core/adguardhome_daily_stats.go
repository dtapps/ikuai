package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/adguardhomedailystats"
)

func SyncAdGuardHomeDailyStatsItem(ctx context.Context, account *ent.AdGuardHomeAccount, item DailyStat) error {

	// 日期
	date := item.Date
	currDNSQueries := item.DNSQueries
	currBlockedFiltering := item.BlockedFiltering
	currReplacedSafebrowsing := item.ReplacedSafebrowsing
	currReplacedParental := item.ReplacedParental

	// 查询记录
	first, err := account.QueryDailyStats().
		Where(adguardhomedailystats.DateEQ(date)).
		Select(
			adguardhomedailystats.FieldID,
			adguardhomedailystats.FieldDNSQueries,
			adguardhomedailystats.FieldBlockedFiltering,
			adguardhomedailystats.FieldReplacedSafebrowsing,
			adguardhomedailystats.FieldReplacedParental,
		).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.AdGuardHomeDailyStats.Create().
			SetAccountID(account.ID).
			SetDate(date).
			SetDNSQueries(currDNSQueries).
			SetBlockedFiltering(currBlockedFiltering).
			SetReplacedSafebrowsing(currReplacedSafebrowsing).
			SetReplacedParental(currReplacedParental).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currDNSQueries != first.DNSQueries || currBlockedFiltering != first.BlockedFiltering || currReplacedSafebrowsing != first.ReplacedSafebrowsing || currReplacedParental != first.ReplacedParental {
			err = first.Update().
				SetDNSQueries(currDNSQueries).
				SetBlockedFiltering(currBlockedFiltering).
				SetReplacedSafebrowsing(currReplacedSafebrowsing).
				SetReplacedParental(currReplacedParental).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedAdGuardHomeDailyStatsItem(ctx context.Context, account *ent.AdGuardHomeAccount, item DailyStat) error {

	// 日期
	date := item.Date
	currDNSQueries := item.DNSQueries
	currBlockedFiltering := item.BlockedFiltering
	currReplacedSafebrowsing := item.ReplacedSafebrowsing
	currReplacedParental := item.ReplacedParental

	// 查询前一天记录，计算增长
	prevDate := date.AddDate(0, 0, -1)
	var prevDNSQueries int64 = 0
	var prevBlockedFiltering int64 = 0
	var prevReplacedSafebrowsing int64 = 0
	var prevReplacedParental int64 = 0
	prev, err := account.QueryDailyStats().
		Where(adguardhomedailystats.DateEQ(prevDate)).
		Select(
			adguardhomedailystats.FieldDNSQueries,
			adguardhomedailystats.FieldBlockedFiltering,
			adguardhomedailystats.FieldReplacedSafebrowsing,
			adguardhomedailystats.FieldReplacedParental,
		).
		First(ctx)
	if err == nil {
		prevDNSQueries = prev.DNSQueries
		prevBlockedFiltering = prev.BlockedFiltering
		prevReplacedSafebrowsing = prev.ReplacedSafebrowsing
		prevReplacedParental = prev.ReplacedParental
	}
	dailyDeltaDNSQueries := currDNSQueries - prevDNSQueries
	dailyDeltaBlockedFiltering := currBlockedFiltering - prevBlockedFiltering
	dailyDeltaReplacedSafebrowsing := currReplacedSafebrowsing - prevReplacedSafebrowsing
	dailyDeltaReplacedParental := currReplacedParental - prevReplacedParental

	// 查询记录
	first, err := account.QueryDailyStats().
		Where(adguardhomedailystats.DateEQ(date)).
		Select(
			adguardhomedailystats.FieldID,
			adguardhomedailystats.FieldDNSQueriesDailyDelta,
			adguardhomedailystats.FieldBlockedFilteringDailyDelta,
			adguardhomedailystats.FieldReplacedSafebrowsingDailyDelta,
			adguardhomedailystats.FieldReplacedParentalDailyDelta,
		).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaDNSQueries != first.DNSQueriesDailyDelta || dailyDeltaBlockedFiltering != first.BlockedFilteringDailyDelta || dailyDeltaReplacedSafebrowsing != first.ReplacedSafebrowsingDailyDelta || dailyDeltaReplacedParental != first.ReplacedParentalDailyDelta {
			err = first.Update().
				SetDNSQueriesDailyDelta(dailyDeltaDNSQueries).
				SetBlockedFilteringDailyDelta(dailyDeltaBlockedFiltering).
				SetReplacedSafebrowsingDailyDelta(dailyDeltaReplacedSafebrowsing).
				SetReplacedParentalDailyDelta(dailyDeltaReplacedParental).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
