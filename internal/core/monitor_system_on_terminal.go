package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/ent/monitorsystemonterminal"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
)

func CalcMonitorSystemOnTerminalAll(ctx context.Context) error {
	list, err := coreDb.MonitorSystemOnTerminal.Query().
		All(ctx)
	if err != nil {
		return err
	}

	for _, item := range list {
		err = CalcMonitorSystemOnTerminalItem(ctx, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func CalcMonitorSystemOnTerminalItem(ctx context.Context, item *ent.MonitorSystemOnTerminal) error {
	now := time.Now()

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.MonitorSystemOnTerminal.UpdateOne(item).
			SetLastMax(item.OnTerminalAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		gotime.SetCurrent(item.Date).Format(),
		monitormetricraw.MetricTypeMonitorSystemOnTerminal,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.MonitorSystemOnTerminal.UpdateOne(item).
		AddOnTerminal(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}

func SyncMonitorSystemOnTerminalItem(ctx context.Context, account *ent.Account, item ikuai.LoadMonitoringItemOnTerminal) error {

	// 日期
	day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currOnTerminal := cast.ToInt64(item.OnTerminal)

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeMonitorSystemOnTerminal).
		SetSubType(monitormetricraw.SubTypeOnTerminal).
		SetIdentifier(gotime.SetCurrent(day).Format()).
		SetValue(currOnTerminal).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询
	first, err := account.QueryMonitorSystemOnTerminals().
		Where(monitorsystemonterminal.DateEQ(day)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建
		err = coreDb.MonitorSystemOnTerminal.Create().
			SetAccountID(account.ID).
			SetDate(day).
			SetOnTerminalAPIValue(currOnTerminal).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新
		if currOnTerminal != first.OnTerminalAPIValue {
			err = coreDb.MonitorSystemOnTerminal.UpdateOne(first).
				SetOnTerminalAPIValue(currOnTerminal).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedMonitorSystemOnTerminalItem(ctx context.Context, account *ent.Account, item ikuai.LoadMonitoringItemOnTerminal) error {

	// 日期
	day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currOnTerminal := cast.ToInt64(item.OnTerminal)

	// 查询前一天记录，计算增长
	prevDay := day.AddDate(0, 0, -1)
	var prevOnTerminal int64 = 0
	prev, err := account.QueryMonitorSystemOnTerminals().
		Where(monitorsystemonterminal.DateEQ(prevDay)).
		Select(
			monitorsystemonterminal.FieldOnTerminalAPIValue,
		).
		First(ctx)
	if err == nil {
		prevOnTerminal = prev.OnTerminalAPIValue
	}
	dailyDeltaOnTerminal := currOnTerminal - prevOnTerminal

	// 查询记录
	first, err := account.QueryMonitorSystemOnTerminals().
		Where(monitorsystemonterminal.DateEQ(day)).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaOnTerminal != first.OnTerminalDailyDelta {
			err = coreDb.MonitorSystemOnTerminal.UpdateOne(first).
				SetOnTerminalDailyDelta(dailyDeltaOnTerminal).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
