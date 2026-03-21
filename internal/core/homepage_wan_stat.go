package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaihomepagewanstat"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
)

func CalcIkuaiHomepageWanStatAll(ctx context.Context) error {
	list, err := coreDb.IkuaiHomepageWanStat.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcIkuaiHomepageWanStatItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcIkuaiHomepageWanStatItem(ctx context.Context, item *ent.IkuaiHomepageWanStat) error {
	now := time.Now()

	identifier := item.Interface
	metricType := monitormetricraw.MetricTypeIkuaiHomepageWanStat

	// 初始化
	if item.TotalLastTime.IsZero() {
		return coreDb.IkuaiHomepageWanStat.UpdateOne(item).
			SetTotal(item.TotalAPIValue).
			SetTotalLastMax(item.TotalAPIValue).
			SetTotalLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	totalDelta, totalNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTotal,
		item.TotalLastTime,
		item.TotalLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.IkuaiHomepageWanStat.UpdateOne(item).
		AddTotal(totalDelta).
		SetTotalLastMax(totalNewMax).
		SetTotalLastTime(now).
		Exec(ctx)
}

func SyncIkuaiHomepageWanStatItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.WANInfo) error {

	currRtt := cast.ToFloat64(item.WanStat.Rtt)
	currTotal := item.WanStat.Total

	identifier := item.WanStat.Interface
	metricType := monitormetricraw.MetricTypeIkuaiHomepageWanStat

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTotal).
		SetIdentifier(identifier).
		SetValue(float64(currTotal)).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryHomepageWanStats().
		Where(ikuaihomepagewanstat.InterfaceEQ(item.WanStat.Interface)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.IkuaiHomepageWanStat.Create().
			SetAccountID(account.ID).
			SetInterface(item.WanStat.Interface).
			SetParentInterface(item.WanStat.ParentInterface).
			SetIPAddr(item.WanStat.IpAddr).
			SetGateway(item.WanStat.Gateway).
			SetInternet(item.WanStat.Internet).
			SetAutoSwitch(item.WanStat.AutoSwitch).
			SetResult(item.WanStat.Result).
			SetErrmsg(item.WanStat.Errmsg).
			SetComment(item.WanStat.Comment).
			SetIsp(item.WanStat.Isp).
			SetRtt(currRtt).
			SetTotalAPIValue(currTotal).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		err = first.Update().
			SetParentInterface(item.WanStat.ParentInterface).
			SetIPAddr(item.WanStat.IpAddr).
			SetGateway(item.WanStat.Gateway).
			SetInternet(item.WanStat.Internet).
			SetAutoSwitch(item.WanStat.AutoSwitch).
			SetResult(item.WanStat.Result).
			SetErrmsg(item.WanStat.Errmsg).
			SetComment(item.WanStat.Comment).
			SetIsp(item.WanStat.Isp).
			SetRtt(currRtt).
			SetTotalAPIValue(currTotal).
			Exec(ctx)
		if err != nil {
			return err
		}

	}

	return nil
}
