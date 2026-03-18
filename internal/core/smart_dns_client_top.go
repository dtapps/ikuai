package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/ent/smartdnsclienttop"
	"ikuai/internal/global"
	"ikuai/internal/helper/smartdns"
	"time"

	"go.dtapp.net/library/utils/gotime"
)

func CalcSmartDnsClientTopAll(ctx context.Context) error {
	list, err := coreDb.SmartDnsClientTop.Query().
		All(ctx)
	if err != nil {
		return err
	}

	for _, item := range list {
		err = CalcSmartDnsClientTopItem(ctx, item)
		if err != nil {
			return err
		}
	}

	return nil
}

func CalcSmartDnsClientTopItem(ctx context.Context, item *ent.SmartDnsClientTop) error {
	now := time.Now()

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.SmartDnsClientTop.UpdateOne(item).
			SetLastMax(item.QueryCountAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		item.ClientIP,
		monitormetricraw.MetricTypeSmartDnsClientTop,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.SmartDnsClientTop.UpdateOne(item).
		AddQueryCount(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}

func SyncSmartDnsClientTopItem(ctx context.Context, account *ent.SmartDnsAccount, item smartdns.ClientTopListItem) error {

	// 客户端IP
	clientIP := item.ClientIP
	currQueryCount := item.QueryCount
	currTimestampStart := gotime.SetCurrentMillisecondUnix(item.TimestampStart).Time
	currTimestampEnd := gotime.SetCurrentMillisecondUnix(item.TimestampEnd).Time

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeSmartDnsClientTop).
		SetSubType(monitormetricraw.SubTypeQueryCount).
		SetIdentifier(clientIP).
		SetValue(currQueryCount).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询客户端IP记录
	first, err := account.QueryClientTops().
		Where(smartdnsclienttop.ClientIPEQ(clientIP)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建客户端IP记录
		err = global.GvaEntDb.SmartDnsClientTop.Create().
			SetAccountID(account.ID).
			SetClientIP(clientIP).
			SetQueryCountAPIValue(currQueryCount).
			SetTimestampStart(currTimestampStart).
			SetTimestampEnd(currTimestampEnd).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新客户端IP记录
		if currQueryCount != first.QueryCountAPIValue && first.TimestampStart.Equal(currTimestampStart) && first.TimestampEnd.Equal(currTimestampEnd) {
			err = global.GvaEntDb.SmartDnsClientTop.UpdateOne(first).
				SetQueryCountAPIValue(currQueryCount).
				SetTimestampStart(currTimestampStart).
				SetTimestampEnd(currTimestampEnd).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
