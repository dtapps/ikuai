package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitorifaceifacestream"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"

	"github.com/spf13/cast"
)

func SyncMonitorIfaceIfaceStreamItem(ctx context.Context, account *ent.Account, item ikuai.LineMonitoringItem) error {

	currTotalUp := cast.ToInt64(item.TotalUp)
	currTotalDown := cast.ToInt64(item.TotalDown)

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
