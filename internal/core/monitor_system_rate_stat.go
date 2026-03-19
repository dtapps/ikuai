package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaimonitorsystemload"
	"ikuai/internal/helper/ikuai"

	"go.dtapp.net/library/utils/gotime"
)

func SyncIkuaiMonitorSystemRateStatItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.GetLoadMonitoringRateStatItem) error {

	// 日期
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currMaxUpload := item.MaxUpload
	currMaxDownload := item.MaxDownload
	currRxPackages := item.RxPackages
	currTxPackages := item.TxPackages

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(ikuaimonitorsystemload.DateEQ(date)).
		Select(
			ikuaimonitorsystemload.FieldID,
			ikuaimonitorsystemload.FieldMaxUpload,
			ikuaimonitorsystemload.FieldMaxDownload,
			ikuaimonitorsystemload.FieldRxPackages,
			ikuaimonitorsystemload.FieldTxPackages,
			ikuaimonitorsystemload.FieldTotalPackages,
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
			err = first.Update().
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

func IncreasedIkuaiMonitorSystemRateStatItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.GetLoadMonitoringRateStatItem) error {

	// 日期
	date := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
	currTotalPackages := item.RxPackages + item.TxPackages

	// 查询前一天记录，计算增长
	prevDay := date.AddDate(0, 0, -1)
	var prevTotalPackages int64 = 0
	prev, err := account.QueryMonitorSystemLoads().
		Where(ikuaimonitorsystemload.DateEQ(prevDay)).
		Select(
			ikuaimonitorsystemload.FieldTotalPackages,
		).
		First(ctx)
	if err == nil {
		prevTotalPackages = prev.TotalPackages
	}
	dailyDeltaTotalPackages := currTotalPackages - prevTotalPackages

	// 查询记录
	first, err := account.QueryMonitorSystemLoads().
		Where(ikuaimonitorsystemload.DateEQ(date)).
		Select(
			ikuaimonitorsystemload.FieldID,
			ikuaimonitorsystemload.FieldTotalPackagesDailyDelta,
		).
		First(ctx)
	if err == nil {
		// 更新记录
		if dailyDeltaTotalPackages != first.TotalPackagesDailyDelta {
			err = first.Update().
				SetTotalPackagesDailyDelta(dailyDeltaTotalPackages).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
