package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/homepagewanstat"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"

	"github.com/spf13/cast"
)

func SyncHomepageWanStatItem(ctx context.Context, account *ent.Account, item ikuai.WANInfo) error {

	currRtt := cast.ToFloat64(item.WanStat.Rtt)
	currTotal := item.WanStat.Total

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
