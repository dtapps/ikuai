package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitorifaceifacestream"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
)

func CalcMonitorIfaceIfaceStreamAll(ctx context.Context) error {
	list, err := coreDb.MonitorIfaceIfaceStream.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcMonitorIfaceIfaceStreamItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcMonitorIfaceIfaceStreamItem(ctx context.Context, item *ent.MonitorIfaceIfaceStream) error {
	now := time.Now()

	// 初始化
	if item.TotalUpLastTime.IsZero() || item.TotalDownLastTime.IsZero() {
		return coreDb.MonitorIfaceIfaceStream.UpdateOne(item).
			SetTotalUp(item.TotalUpAPIValue).
			SetTotalUpLastMax(item.TotalUpAPIValue).
			SetTotalUpLastTime(now).
			SetTotalDown(item.TotalDownAPIValue).
			SetTotalDownLastMax(item.TotalDownAPIValue).
			SetTotalDownLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	hitDelta, hitNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		item.Interface,
		monitormetricraw.MetricTypeMonitorIfaceIfaceStream,
		monitormetricraw.SubTypeTotalUp,
		item.TotalUpLastTime,
		item.TotalUpLastMax,
	)
	if err != nil {
		return err
	}
	missDelta, missNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		item.Interface,
		monitormetricraw.MetricTypeMonitorIfaceIfaceStream,
		monitormetricraw.SubTypeTotalDown,
		item.TotalDownLastTime,
		item.TotalDownLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.MonitorIfaceIfaceStream.UpdateOne(item).
		AddTotalUp(hitDelta).
		SetTotalUpLastMax(hitNewMax).
		SetTotalUpLastTime(now).
		AddTotalDown(missDelta).
		SetTotalDownLastMax(missNewMax).
		SetTotalDownLastTime(now).
		Exec(ctx)
}

func SyncMonitorIfaceIfaceStreamItem(ctx context.Context, account *ent.Account, item ikuai.LineMonitoringItem) error {

	currTotalUp := cast.ToInt64(item.TotalUp)
	currTotalDown := cast.ToInt64(item.TotalDown)

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeMonitorIfaceIfaceStream).
		SetSubType(monitormetricraw.SubTypeTotalUp).
		SetIdentifier(item.Interface).
		SetValue(currTotalUp).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeMonitorIfaceIfaceStream).
		SetSubType(monitormetricraw.SubTypeTotalDown).
		SetIdentifier(item.Interface).
		SetValue(currTotalDown).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询
	first, err := account.QueryMonitorIfaceIfaceStreams().
		Where(monitorifaceifacestream.InterfaceEQ(item.Interface)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建
		err = global.GvaEntDb.MonitorIfaceIfaceStream.Create().
			SetAccountID(account.ID).
			SetInterface(item.Interface).
			SetIPAddr(item.IpAddr).
			SetTotalUp(currTotalUp).             // 记录永久累计值
			SetTotalUpAPIValue(currTotalUp).     // 记录原始参考值
			SetTotalDown(currTotalDown).         // 记录永久累计值
			SetTotalDownAPIValue(currTotalDown). // 记录原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	} else {

		// 计算增量
		var deltaTotalUp int64
		if currTotalUp < first.TotalUpAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalUp = currTotalUp
		} else {
			// 正常增量
			deltaTotalUp = currTotalUp - first.TotalUpAPIValue
		}

		var deltaTotalDown int64
		if currTotalDown < first.TotalDownAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalDown = currTotalDown
		} else {
			// 正常增量
			deltaTotalDown = currTotalDown - first.TotalDownAPIValue
		}

		newTotalUp := first.TotalUp + deltaTotalUp
		newTotalDown := first.TotalDown + deltaTotalDown

		// 更新
		err = global.GvaEntDb.MonitorIfaceIfaceStream.UpdateOne(first).
			SetIPAddr(item.IpAddr).
			SetTotalUp(newTotalUp).              // 更新永久累计值
			SetTotalUpAPIValue(currTotalUp).     // 更新原始参考值
			SetTotalDown(newTotalDown).          // 更新永久累计值
			SetTotalDownAPIValue(currTotalDown). // 更新原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
