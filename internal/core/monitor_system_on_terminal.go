package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaimonitorsystemload"
	"ikuai/internal/helper/ikuai"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
)

func SyncIkuaiMonitorSystemOnTerminalItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.LoadMonitoringItemOnTerminal) error {

	// 日期
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currOnTerminal := cast.ToInt64(item.OnTerminal)

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(ikuaimonitorsystemload.DateEQ(date)).
		Select(
			ikuaimonitorsystemload.FieldID,
			ikuaimonitorsystemload.FieldOnTerminal,
		).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.IkuaiMonitorSystemLoad.Create().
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
			err = first.Update().
				SetOnTerminal(currOnTerminal).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedIkuaiMonitorSystemOnTerminalItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.LoadMonitoringItemOnTerminal) error {

	// 日期
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currOnTerminal := cast.ToInt64(item.OnTerminal)

	// 查询前一天记录，计算增长
	prevDay := date.AddDate(0, 0, -1)
	var prevOnTerminal int64 = 0
	prev, err := account.QueryMonitorSystemLoads().
		Where(ikuaimonitorsystemload.DateEQ(prevDay)).
		Select(
			ikuaimonitorsystemload.FieldOnTerminal,
		).
		First(ctx)
	if err == nil {
		prevOnTerminal = prev.OnTerminal
	}
	dailyDeltaOnTerminal := currOnTerminal - prevOnTerminal

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(ikuaimonitorsystemload.DateEQ(date)).
		Select(
			ikuaimonitorsystemload.FieldID,
			ikuaimonitorsystemload.FieldOnTerminal,
		).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaOnTerminal != first.OnTerminalDailyDelta {
			err = first.Update().
				SetOnTerminalDailyDelta(dailyDeltaOnTerminal).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
