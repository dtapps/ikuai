package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/ent/smartdnsdnsquery"
	"ikuai/internal/helper/smartdns"
	"time"

	"go.dtapp.net/library/utils/gotime"
)

func CalcSmartDnsDnsQueryAll(ctx context.Context) error {
	list, err := coreDb.SmartDnsDnsQuery.Query().
		All(ctx)
	if err != nil {
		return err
	}

	for _, item := range list {
		err = CalcSmartDnsDnsQueryItem(ctx, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func CalcSmartDnsDnsQueryItem(ctx context.Context, item *ent.SmartDnsDnsQuery) error {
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
		item.AccountID,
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

func SyncSmartDnsDnsQueryItem(ctx context.Context, account *ent.SmartDnsAccount, item smartdns.DailyQueryCountItem) error {

	// 日期
	day := gotime.SetCurrentParse(item.Day).Time
	currQueryCount := item.QueryCount

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeSmartDnsDnsQuery).
		SetSubType(monitormetricraw.SubTypeQueryCount).
		SetIdentifier(gotime.SetCurrent(day).Format()).
		SetValue(currQueryCount).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询当天记录
	first, err := account.QueryDNSQueries().
		Where(smartdnsdnsquery.DateEQ(day)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建当天记录
		err = coreDb.SmartDnsDnsQuery.Create().
			SetAccountID(account.ID).
			SetDate(day).
			SetQueryCountAPIValue(currQueryCount).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新当天记录
		if currQueryCount != first.QueryCountAPIValue {
			err = coreDb.SmartDnsDnsQuery.UpdateOne(first).
				SetQueryCountAPIValue(currQueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedSmartDnsDnsQueryItem(ctx context.Context, account *ent.SmartDnsAccount, item smartdns.DailyQueryCountItem) error {

	// 日期
	day := gotime.SetCurrentParse(item.Day).Time
	currQueryCount := item.QueryCount

	// 查询前一天记录，计算增长
	prevDay := day.AddDate(0, 0, -1)
	var prevQueryCount int64 = 0
	prev, err := account.QueryDNSQueries().
		Where(smartdnsdnsquery.DateEQ(prevDay)).
		Select(
			smartdnsdnsquery.FieldQueryCountAPIValue,
		).
		First(ctx)
	if err == nil {
		prevQueryCount = prev.QueryCountAPIValue
	}
	dailyDeltaQueryCount := currQueryCount - prevQueryCount

	// 查询记录
	first, err := account.QueryDNSQueries().
		Where(smartdnsdnsquery.DateEQ(day)).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaQueryCount != first.QueryCountDailyDelta {
			err = coreDb.SmartDnsDnsQuery.UpdateOne(first).
				SetQueryCountDailyDelta(dailyDeltaQueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
