package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/adguardhomednsquery"
	"ikuai/internal/ent/monitormetricraw"
	"time"

	"go.dtapp.net/library/utils/gotime"
)

func CalcAdGuardHomeDnsQueryAll(ctx context.Context) error {
	list, err := coreDb.AdGuardHomeDnsQuery.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcAdGuardHomeDnsQueryItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcAdGuardHomeDnsQueryItem(ctx context.Context, item *ent.AdGuardHomeDnsQuery) error {
	now := time.Now()

	// 初始化
	if item.CountLastTime.IsZero() {
		return coreDb.AdGuardHomeDnsQuery.UpdateOne(item).
			SetCount(item.CountAPIValue).
			SetCountLastMax(item.CountAPIValue).
			SetCountLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		gotime.SetCurrent(item.Date).Format(),
		monitormetricraw.MetricTypeAdGuardHomeDnsQuery,
		monitormetricraw.SubTypeCount,
		item.CountLastTime,
		item.CountLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.AdGuardHomeDnsQuery.UpdateOne(item).
		AddCount(delta).
		SetCountLastMax(newMax).
		SetCountLastTime(now).
		Exec(ctx)
}

func SyncAdGuardHomeDnsQueryItem(ctx context.Context, account *ent.AdGuardHomeAccount, item DailyStat) error {

	// 日期
	day := item.Date
	currCount := item.Count

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeAdGuardHomeDnsQuery).
		SetSubType(monitormetricraw.SubTypeCount).
		SetIdentifier(gotime.SetCurrent(day).Format()).
		SetValue(currCount).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询当天记录
	first, err := account.QueryDNSQueries().
		Where(adguardhomednsquery.DateEQ(day)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建当天记录
		err = coreDb.AdGuardHomeDnsQuery.Create().
			SetAccountID(account.ID).
			SetDate(day).
			SetCountAPIValue(currCount).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新当天记录
		if currCount != first.CountAPIValue {
			err = coreDb.AdGuardHomeDnsQuery.UpdateOne(first).
				SetCountAPIValue(currCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedAdGuardHomeDnsQueryItem(ctx context.Context, account *ent.AdGuardHomeAccount, item DailyStat) error {

	// 日期
	day := item.Date
	currCount := item.Count

	// 查询前一天记录，计算增长
	prevDay := day.AddDate(0, 0, -1)
	var prevCount int64 = 0
	prev, err := account.QueryDNSQueries().
		Where(adguardhomednsquery.DateEQ(prevDay)).
		Select(
			adguardhomednsquery.FieldCountAPIValue,
		).
		First(ctx)
	if err == nil {
		prevCount = prev.CountAPIValue
	}
	dailyDeltaCount := currCount - prevCount

	// 查询记录
	first, err := account.QueryDNSQueries().
		Where(adguardhomednsquery.DateEQ(day)).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaCount != first.CountDailyDelta {
			err = coreDb.AdGuardHomeDnsQuery.UpdateOne(first).
				SetCountDailyDelta(dailyDeltaCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
