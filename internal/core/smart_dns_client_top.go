package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/ent/smartdnsclienttop"
	"ikuai/internal/helper/smartdns"
	"log/slog"
	"time"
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

	identifier := item.ClientIP
	metricType := monitormetricraw.MetricTypeSmartDnsClientTop

	// 初始化
	if item.CountLastTime.IsZero() {
		return coreDb.SmartDnsClientTop.UpdateOne(item).
			SetCount(item.CountAPIValue).
			SetCountLastMax(item.CountAPIValue).
			SetCountLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	countDelta, countNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeCount,
		item.CountLastTime,
		item.CountLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	if item.Count == countDelta && item.CountLastMax == countNewMax {
		coreLogger.DebugContext(ctx, "无新增数据",
			slog.String("identifier", identifier),
			slog.String("metricType", metricType.String()),
			slog.Int64("countDelta", int64(countDelta)),
			slog.Int64("countNewMax", int64(countNewMax)),
		)
		return nil
	}
	return coreDb.SmartDnsClientTop.UpdateOne(item).
		AddCount(countDelta).
		SetCountLastMax(countNewMax).
		SetCountLastTime(now).
		Exec(ctx)
}

func SyncSmartDnsClientTopItem(ctx context.Context, account *ent.SmartDnsAccount, item smartdns.ClientTopListItem) error {

	// 客户端IP
	clientIP := item.ClientIP
	currQueryCount := item.QueryCount

	identifier := item.ClientIP
	metricType := monitormetricraw.MetricTypeSmartDnsDomainTop

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeCount).
		SetIdentifier(identifier).
		SetValue(currQueryCount).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryClientTops().
		Where(smartdnsclienttop.ClientIPEQ(clientIP)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.SmartDnsClientTop.Create().
			SetAccountID(account.ID).
			SetClientIP(clientIP).
			SetCountAPIValue(currQueryCount).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currQueryCount != first.CountAPIValue {
			err = coreDb.SmartDnsClientTop.UpdateOne(first).
				SetCountAPIValue(currQueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
