package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/ent/monitorsystemconnnum"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
)

func CalcMonitorSystemConnNumAll(ctx context.Context) error {
	list, err := coreDb.MonitorSystemConnNum.Query().
		All(ctx)
	if err != nil {
		return err
	}

	for _, item := range list {
		err = CalcMonitorSystemConnNumItem(ctx, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func CalcMonitorSystemConnNumItem(ctx context.Context, item *ent.MonitorSystemConnNum) error {
	now := time.Now()

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.MonitorSystemConnNum.UpdateOne(item).
			SetLastMax(item.ConnNumAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		gotime.SetCurrent(item.Date).Format(),
		monitormetricraw.MetricTypeMonitorSystemConnNum,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.MonitorSystemConnNum.UpdateOne(item).
		AddConnNum(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}

func SyncMonitorSystemConnNumItem(ctx context.Context, account *ent.Account, item ikuai.LoadMonitoringItemConnNum) error {

	// 日期
	day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currConnNum := cast.ToInt64(item.ConnNum)

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeMonitorSystemConnNum).
		SetSubType(monitormetricraw.SubTypeConnNum).
		SetIdentifier(gotime.SetCurrent(day).Format()).
		SetValue(currConnNum).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询
	first, err := account.QueryMonitorSystemConnNums().
		Where(monitorsystemconnnum.DateEQ(day)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建
		err = coreDb.MonitorSystemConnNum.Create().
			SetAccountID(account.ID).
			SetDate(day).
			SetConnNumAPIValue(currConnNum).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新
		if currConnNum != first.ConnNumAPIValue {
			err = coreDb.MonitorSystemConnNum.UpdateOne(first).
				SetConnNumAPIValue(currConnNum).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedMonitorSystemConnNumItem(ctx context.Context, account *ent.Account, item ikuai.LoadMonitoringItemConnNum) error {

	// 日期
	day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currConnNum := cast.ToInt64(item.ConnNum)

	// 查询前一天记录，计算增长
	prevDay := day.AddDate(0, 0, -1)
	var prevConnNum int64 = 0
	prev, err := account.QueryMonitorSystemConnNums().
		Where(monitorsystemconnnum.DateEQ(prevDay)).
		Select(
			monitorsystemconnnum.FieldConnNumAPIValue,
		).
		First(ctx)
	if err == nil {
		prevConnNum = prev.ConnNumAPIValue
	}
	dailyDeltaConnNum := currConnNum - prevConnNum

	// 查询记录
	first, err := account.QueryMonitorSystemConnNums().
		Where(monitorsystemconnnum.DateEQ(day)).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaConnNum != first.ConnNumDailyDelta {
			err = coreDb.MonitorSystemConnNum.UpdateOne(first).
				SetConnNumDailyDelta(dailyDeltaConnNum).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
