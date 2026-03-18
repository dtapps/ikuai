package core

import (
	"context"
	"fmt"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitorlanip"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"
	"ikuai/internal/types"
	"time"

	"go.dtapp.net/library/utils/gotime"
)

func CalcMonitorLanipAll(ctx context.Context) error {
	list, err := coreDb.MonitorLanip.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcMonitorLanipItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcMonitorLanipItem(ctx context.Context, item *ent.MonitorLanip) error {
	now := time.Now()

	// 初始化
	if item.TotalUpLastTime.IsZero() || item.TotalDownLastTime.IsZero() || item.TodayTotalLastTime.IsZero() {
		return coreDb.MonitorLanip.UpdateOne(item).
			SetTotalUp(item.TotalUpAPIValue).
			SetTotalUpLastMax(item.TotalUpAPIValue).
			SetTotalUpLastTime(now).
			SetTotalDown(item.TotalDownAPIValue).
			SetTotalDownLastMax(item.TotalDownAPIValue).
			SetTotalDownLastTime(now).
			SetTodayTotal(item.TodayTotalAPIValue).
			SetTodayTotalLastMax(item.TodayTotalAPIValue).
			SetTodayTotalLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	totalUpDelta, totalUpNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		fmt.Sprintf("%s-%s", item.MAC, item.IPVersion),
		monitormetricraw.MetricTypeMonitorLanip,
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
		fmt.Sprintf("%s-%s", item.MAC, item.IPVersion),
		monitormetricraw.MetricTypeMonitorLanip,
		monitormetricraw.SubTypeTotalDown,
		item.TotalDownLastTime,
		item.TotalDownLastMax,
	)
	if err != nil {
		return err
	}
	todayTotalDelta, todayTotalNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		fmt.Sprintf("%s-%s", item.MAC, item.IPVersion),
		monitormetricraw.MetricTypeMonitorLanip,
		monitormetricraw.SubTypeTodayTotal,
		item.TodayTotalLastTime,
		item.TodayTotalLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.MonitorLanip.UpdateOne(item).
		AddTotalUp(totalUpDelta).
		SetTotalUpLastMax(totalUpNewMax).
		SetTotalUpLastTime(now).
		AddTotalDown(totalDownDelta).
		SetTotalDownLastMax(totalDownNewMax).
		SetTotalDownLastTime(now).
		AddTodayTotal(todayTotalDelta).
		SetTodayTotalLastMax(todayTotalNewMax).
		SetTodayTotalLastTime(now).
		Exec(ctx)
}

func SyncMonitorLanipItem(ctx context.Context, account *ent.Account, item ikuai.TerminalMonitoringitem, currIPVersion monitorlanip.IPVersion) error {

	currTtermname := item.Termname
	currIPAddr := item.IPAddr
	currLinkAddr := item.LinkAddr
	currMac := item.Mac
	currInterface := item.Interface
	currTotalUp := item.TotalUp
	currTotalDown := item.TotalDown
	currTodayTotal := item.TodayTotal
	currUptime := gotime.SetCurrentParse(item.Uptime).Time
	currClientType := item.ClientType
	currClientTypeID := item.ClientTypeID
	currClientVendor := item.ClientVendor
	currClientModel := types.UnescapeIfNeeded(item.ClientModel)

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeMonitorLanip).
		SetSubType(monitormetricraw.SubTypeTotalUp).
		SetIdentifier(fmt.Sprintf("%s-%s", currMac, currIPVersion)).
		SetValue(currTotalUp).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeMonitorLanip).
		SetSubType(monitormetricraw.SubTypeTotalDown).
		SetIdentifier(fmt.Sprintf("%s-%s", currMac, currIPVersion)).
		SetValue(currTotalDown).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeMonitorLanip).
		SetSubType(monitormetricraw.SubTypeTodayTotal).
		SetIdentifier(fmt.Sprintf("%s-%s", currMac, currIPVersion)).
		SetValue(currTodayTotal).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryMonitorLanips().
		Where(monitorlanip.MACEQ(currMac)).
		Where(monitorlanip.IPVersionEQ(currIPVersion)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = global.GvaEntDb.MonitorLanip.Create().
			SetAccountID(account.ID).
			SetTermname(currTtermname).
			SetIPAddr(currIPAddr).
			SetLinkAddr(currLinkAddr).
			SetIPVersion(currIPVersion).
			SetMAC(currMac).
			SetInterface(currInterface).
			SetTotalUpAPIValue(currTotalUp).
			SetTotalDownAPIValue(currTotalDown).
			SetTodayTotalAPIValue(currTodayTotal).
			SetUptime(currUptime).
			SetClientType(currClientType).
			SetClientTypeid(currClientTypeID).
			SetClientVendor(currClientVendor).
			SetClientModel(currClientModel).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		err = global.GvaEntDb.MonitorLanip.UpdateOne(first).
			SetTermname(currTtermname).
			SetIPAddr(currIPAddr).
			SetLinkAddr(currLinkAddr).
			SetInterface(currInterface).
			SetTotalUpAPIValue(currTotalUp).
			SetTotalDownAPIValue(currTotalDown).
			SetTodayTotalAPIValue(currTodayTotal).
			SetUptime(currUptime).
			SetClientType(currClientType).
			SetClientTypeid(currClientTypeID).
			SetClientVendor(currClientVendor).
			SetClientModel(currClientModel).
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
