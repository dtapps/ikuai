package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitorsystemload"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"

	"go.dtapp.net/library/utils/gotime"
)

func SyncMonitorSystemRateStatItem(ctx context.Context, account *ent.Account, item ikuai.GetLoadMonitoringRateStatItem) error {

	// 日期
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currMaxUpload := item.MaxUpload
	currMaxDownload := item.MaxDownload
	currRxPackages := item.RxPackages
	currTxPackages := item.TxPackages

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(monitorsystemload.DateEQ(date)).
		Select(
			monitorsystemload.FieldID,
			monitorsystemload.FieldMaxUpload,
			monitorsystemload.FieldMaxDownload,
			monitorsystemload.FieldRxPackages,
			monitorsystemload.FieldTxPackages,
			monitorsystemload.FieldTotalPackages,
		).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = global.GvaEntDb.MonitorSystemLoad.Create().
			SetAccountID(account.ID).
			SetDate(date).
			SetMaxUpload(currMaxUpload).
			SetMaxDownload(currMaxDownload).
			SetRxPackages(currRxPackages).
			SetTxPackages(currTxPackages).
			SetTotalPackages(currRxPackages + currTxPackages).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currMaxUpload != first.MaxUpload || currMaxDownload != first.MaxDownload || currRxPackages != first.RxPackages || currTxPackages != first.TxPackages {
			err = global.GvaEntDb.MonitorSystemLoad.UpdateOne(first).
				SetMaxUpload(currMaxUpload).
				SetMaxDownload(currMaxDownload).
				SetRxPackages(currRxPackages).
				SetTxPackages(currTxPackages).
				SetTotalPackages(currRxPackages + currTxPackages).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func IncreasedMonitorSystemRateStatItem(ctx context.Context, account *ent.Account, item ikuai.GetLoadMonitoringRateStatItem) error {

	// 日期
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currTotalPackages := item.RxPackages + item.TxPackages

	// 查询前一天记录，计算增长
	prevDay := date.AddDate(0, 0, -1)
	var prevTotalPackages int64 = 0
	prev, err := account.QueryMonitorSystemLoads().
		Where(monitorsystemload.DateEQ(prevDay)).
		Select(
			monitorsystemload.FieldTotalPackages,
		).
		First(ctx)
	if err == nil {
		prevTotalPackages = prev.TotalPackages
	}
	dailyDeltaTotalPackages := currTotalPackages - prevTotalPackages

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(monitorsystemload.DateEQ(date)).
		Select(
			monitorsystemload.FieldID,
			monitorsystemload.FieldTotalPackagesDailyDelta,
		).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaTotalPackages != first.TotalPackagesDailyDelta {
			err = global.GvaEntDb.MonitorSystemLoad.UpdateOne(first).
				SetTotalPackagesDailyDelta(dailyDeltaTotalPackages).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
