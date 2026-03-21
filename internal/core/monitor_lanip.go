package core

import (
	"context"
	"fmt"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaimonitorlanip"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/helper/ikuai"
	"ikuai/internal/types"
	"time"

	"go.dtapp.net/library/utils/gotime"
)

func CalcIkuaiMonitorLanipAll(ctx context.Context) error {
	list, err := coreDb.IkuaiMonitorLanip.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcIkuaiMonitorLanipItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcIkuaiMonitorLanipItem(ctx context.Context, item *ent.IkuaiMonitorLanip) error {
	now := time.Now()

	identifier := fmt.Sprintf("%s-%s", item.MAC, item.IPVersion)
	metricType := monitormetricraw.MetricTypeIkuaiMonitorLanip

	// 初始化
	if item.TotalUpLastTime.IsZero() || item.TotalDownLastTime.IsZero() || item.TodayTotalLastTime.IsZero() {
		return coreDb.IkuaiMonitorLanip.UpdateOne(item).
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
	todayTotalDelta, todayTotalNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTodayTotal,
		item.TodayTotalLastTime,
		item.TodayTotalLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.IkuaiMonitorLanip.UpdateOne(item).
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

func SyncIkuaiMonitorLanipItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.TerminalMonitoringitem, iPVersion ikuaimonitorlanip.IPVersion) error {

	currTtermname := item.Termname
	currIPAddr := item.IPAddr
	currLinkAddr := item.LinkAddr
	currIPVersion := iPVersion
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

	identifier := fmt.Sprintf("%s-%s", item.Mac, iPVersion)
	metricType := monitormetricraw.MetricTypeIkuaiMonitorLanip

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
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTodayTotal).
		SetIdentifier(identifier).
		SetValue(float64(currTodayTotal)).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryMonitorLanips().
		Where(ikuaimonitorlanip.MACEQ(currMac)).
		Where(ikuaimonitorlanip.IPVersionEQ(currIPVersion)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.IkuaiMonitorLanip.Create().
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
		err = first.Update().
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
