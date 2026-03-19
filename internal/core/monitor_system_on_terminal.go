package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitorsystemload"
	"ikuai/internal/helper/ikuai"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
)

func SyncMonitorSystemOnTerminalItem(ctx context.Context, account *ent.Account, item ikuai.LoadMonitoringItemOnTerminal) error {

	// 日期
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currOnTerminal := cast.ToInt64(item.OnTerminal)

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(monitorsystemload.DateEQ(date)).
		Select(
			monitorsystemload.FieldID,
			monitorsystemload.FieldOnTerminal,
		).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.MonitorSystemLoad.Create().
			SetAccountID(account.ID).
			SetDate(date).
			SetOnTerminal(currOnTerminal).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currOnTerminal != first.OnTerminal {
			err = coreDb.MonitorSystemLoad.UpdateOne(first).
				SetOnTerminal(currOnTerminal).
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
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currOnTerminal := cast.ToInt64(item.OnTerminal)

	// 查询前一天记录，计算增长
	prevDay := date.AddDate(0, 0, -1)
	var prevOnTerminal int64 = 0
	prev, err := account.QueryMonitorSystemLoads().
		Where(monitorsystemload.DateEQ(prevDay)).
		Select(
			monitorsystemload.FieldOnTerminal,
		).
		First(ctx)
	if err == nil {
		prevOnTerminal = prev.OnTerminal
	}
	dailyDeltaOnTerminal := currOnTerminal - prevOnTerminal

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(monitorsystemload.DateEQ(date)).
		Select(
			monitorsystemload.FieldID,
			monitorsystemload.FieldOnTerminal,
		).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaOnTerminal != first.OnTerminalDailyDelta {
			err = coreDb.MonitorSystemLoad.UpdateOne(first).
				SetOnTerminalDailyDelta(dailyDeltaOnTerminal).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
