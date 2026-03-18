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
