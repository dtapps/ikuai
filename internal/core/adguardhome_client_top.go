package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/adguardhomeclienttop"
	"ikuai/internal/ent/monitormetricraw"
	"log/slog"
	"time"
)

func CalcAdGuardHomeClientTopAll(ctx context.Context) error {
	list, err := coreDb.AdGuardHomeClientTop.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcAdGuardHomeClientTopItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcAdGuardHomeClientTopItem(ctx context.Context, item *ent.AdGuardHomeClientTop) error {
	now := time.Now()

	identifier := item.ClientIP
	metricType := monitormetricraw.MetricTypeAdGuardHomeClientTop

	// 初始化
	if item.CountLastTime.IsZero() {
		return coreDb.AdGuardHomeClientTop.UpdateOne(item).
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
	return coreDb.AdGuardHomeClientTop.UpdateOne(item).
		AddCount(countDelta).
		SetCountLastMax(countNewMax).
		SetCountLastTime(now).
		Exec(ctx)
}

func SyncAdGuardHomeClientTopItem(ctx context.Context, account *ent.AdGuardHomeAccount, clientIP string, currCount int64) error {

	identifier := clientIP
	metricType := monitormetricraw.MetricTypeAdGuardHomeClientTop

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeCount).
		SetIdentifier(identifier).
		SetValue(currCount).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryClientTops().
		Where(adguardhomeclienttop.ClientIPEQ(clientIP)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.AdGuardHomeClientTop.Create().
			SetAccountID(account.ID).
			SetClientIP(clientIP).
			SetCountAPIValue(currCount).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currCount != first.CountAPIValue {
			err = coreDb.AdGuardHomeClientTop.UpdateOne(first).
				SetCountAPIValue(currCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
