package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaimonitorsystemload"
	"ikuai/internal/helper/ikuai"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
)

func SyncIkuaiMonitorSystemConnNumItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.LoadMonitoringItemConnNum) error {

	// 日期
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currConnNum := cast.ToInt64(item.ConnNum)

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(ikuaimonitorsystemload.DateEQ(date)).
		Select(
			ikuaimonitorsystemload.FieldID,
			ikuaimonitorsystemload.FieldConnNum,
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
			SetConnNum(currConnNum).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currConnNum != first.ConnNum {
			err = first.Update().
				SetConnNum(currConnNum).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedIkuaiMonitorSystemConnNumItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.LoadMonitoringItemConnNum) error {

	// 日期
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currConnNum := cast.ToInt64(item.ConnNum)

	// 查询前一天记录，计算增长
	prevDay := date.AddDate(0, 0, -1)
	var prevConnNum int64 = 0
	prev, err := account.QueryMonitorSystemLoads().
		Where(ikuaimonitorsystemload.DateEQ(prevDay)).
		Select(
			ikuaimonitorsystemload.FieldConnNum,
		).
		First(ctx)
	if err == nil {
		prevConnNum = prev.ConnNum
	}
	dailyDeltaConnNum := currConnNum - prevConnNum

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(ikuaimonitorsystemload.DateEQ(date)).
		Select(
			ikuaimonitorsystemload.FieldID,
			ikuaimonitorsystemload.FieldConnNum,
		).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaConnNum != first.ConnNumDailyDelta {
			err = first.Update().
				SetConnNumDailyDelta(dailyDeltaConnNum).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
