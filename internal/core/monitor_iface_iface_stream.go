package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaimonitorifaceifacestream"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
)

func CalcIkuaiMonitorIfaceIfaceStreamAll(ctx context.Context) error {
	list, err := coreDb.IkuaiMonitorIfaceIfaceStream.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcIkuaiMonitorIfaceIfaceStreamItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcIkuaiMonitorIfaceIfaceStreamItem(ctx context.Context, item *ent.IkuaiMonitorIfaceIfaceStream) error {
	now := time.Now()

	identifier := item.Interface
	metricType := monitormetricraw.MetricTypeIkuaiMonitorIfaceIfaceStream

	// 初始化
	if item.TotalUpLastTime.IsZero() || item.TotalDownLastTime.IsZero() {
		return coreDb.IkuaiMonitorIfaceIfaceStream.UpdateOne(item).
			SetTotalUp(item.TotalUpAPIValue).
			SetTotalUpLastMax(item.TotalUpAPIValue).
			SetTotalUpLastTime(now).
			SetTotalDown(item.TotalDownAPIValue).
			SetTotalDownLastMax(item.TotalDownAPIValue).
			SetTotalDownLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	totalUpDelta, totalUpNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTotalUp,
		item.TotalUpLastTime,
		item.TotalUpLastMax,
	)
	if err != nil {
		return err
	}
	totalDownDelta, totalDownNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTotalDown,
		item.TotalDownLastTime,
		item.TotalDownLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.IkuaiMonitorIfaceIfaceStream.UpdateOne(item).
		AddTotalUp(totalUpDelta).
		SetTotalUpLastMax(totalUpNewMax).
		SetTotalUpLastTime(now).
		AddTotalDown(totalDownDelta).
		SetTotalDownLastMax(totalDownNewMax).
		SetTotalDownLastTime(now).
		Exec(ctx)
}

func SyncIkuaiMonitorIfaceIfaceStreamItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.LineMonitoringItem) error {

	currTotalUp := cast.ToInt64(item.TotalUp)
	currTotalDown := cast.ToInt64(item.TotalDown)

	identifier := item.Interface
	metricType := monitormetricraw.MetricTypeIkuaiMonitorIfaceIfaceStream

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTotalUp).
		SetIdentifier(identifier).
		SetValue(float64(currTotalUp)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTotalDown).
		SetIdentifier(identifier).
		SetValue(float64(currTotalDown)).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryMonitorIfaceIfaceStreams().
		Where(ikuaimonitorifaceifacestream.InterfaceEQ(item.Interface)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.IkuaiMonitorIfaceIfaceStream.Create().
			SetAccountID(account.ID).
			SetInterface(item.Interface).
			SetIPAddr(item.IpAddr).
			SetTotalUpAPIValue(currTotalUp).
			SetTotalDownAPIValue(currTotalDown).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if item.IpAddr != first.IPAddr || currTotalUp != first.TotalUpAPIValue || currTotalDown != first.TotalDownAPIValue {
			err = first.Update().
				SetIPAddr(item.IpAddr).
				SetTotalUpAPIValue(currTotalUp).
				SetTotalDownAPIValue(currTotalDown).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
