package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/homepagewanstat"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
)

func CalcHomepageWanStatAll(ctx context.Context) error {
	list, err := coreDb.HomepageWanStat.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcHomepageWanStatItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcHomepageWanStatItem(ctx context.Context, item *ent.HomepageWanStat) error {
	now := time.Now()

	// 初始化
	if item.TotalLastTime.IsZero() {
		return coreDb.HomepageWanStat.UpdateOne(item).
			SetTotal(item.TotalAPIValue).
			SetTotalLastMax(item.TotalAPIValue).
			SetTotalLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	hitDelta, hitNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		item.Interface,
		monitormetricraw.MetricTypeHomepageWanStat,
		monitormetricraw.SubTypeTotal,
		item.TotalLastTime,
		item.TotalLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.HomepageWanStat.UpdateOne(item).
		AddTotal(hitDelta).
		SetTotalLastMax(hitNewMax).
		SetTotalLastTime(now).
		Exec(ctx)
}

func SyncHomepageWanStatItem(ctx context.Context, account *ent.Account, item ikuai.WANInfo) error {

	currRtt := cast.ToFloat64(item.WanStat.Rtt)
	currTotal := item.WanStat.Total

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeHomepageWanStat).
		SetSubType(monitormetricraw.SubTypeTotal).
		SetIdentifier(item.WanStat.Interface).
		SetValue(currTotal).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询
	first, err := account.QueryHomepageWanStats().
		Where(homepagewanstat.InterfaceEQ(item.WanStat.Interface)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建
		err = global.GvaEntDb.HomepageWanStat.Create().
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
			SetTotal(currTotal).         // 记录永久累计值
			SetTotalAPIValue(currTotal). // 记录原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {

		// 计算增量
		var deltaTotal int64
		if currTotal < first.TotalAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotal = currTotal
		} else {
			// 正常增量
			deltaTotal = currTotal - first.TotalAPIValue
		}

		newTotal := first.Total + deltaTotal

		// 更新
		err = global.GvaEntDb.HomepageWanStat.UpdateOne(first).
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
			SetTotal(newTotal).          // 更新永久累计值
			SetTotalAPIValue(currTotal). // 更新原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	}

	return nil
}
