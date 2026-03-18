package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ipv6stream"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"

	"github.com/spf13/cast"
)

func SyncIpv6StreamItem(ctx context.Context, account *ent.Account, item ikuai.IPv6LineMonitoringItem) error {

	currTotalUpload := cast.ToInt64(item.TotalUpload)
	currTotalDownload := cast.ToInt64(item.TotalDownload)

	// 查询
	first, err := account.QueryIpv6Streams().
		Where(ipv6stream.InterfaceEQ(item.Interface)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建
		err = global.GvaEntDb.Ipv6Stream.Create().
			SetAccountID(account.ID).
			SetInterface(item.Interface).
			SetTotalUpload(currTotalUpload).             // 记录永久累计值
			SetTotalUploadAPIValue(currTotalUpload).     // 记录原始参考值
			SetTotalDownload(currTotalDownload).         // 记录永久累计值
			SetTotalDownloadAPIValue(currTotalDownload). // 记录原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	} else {

		// 计算增量
		var deltaTotalUpload int64
		if currTotalUpload < first.TotalUploadAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalUpload = currTotalUpload
		} else {
			// 正常增量
			deltaTotalUpload = currTotalUpload - first.TotalUploadAPIValue
		}

		var deltaTotalDownload int64
		if currTotalDownload < first.TotalDownloadAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalDownload = currTotalDownload
		} else {
			// 正常增量
			deltaTotalDownload = currTotalDownload - first.TotalDownloadAPIValue
		}

		newTotalUpload := first.TotalUpload + deltaTotalUpload
		newTotalDownload := first.TotalDownload + deltaTotalDownload

		// 更新
		err = global.GvaEntDb.Ipv6Stream.UpdateOne(first).
			SetTotalUpload(newTotalUpload).              // 更新永久累计值
			SetTotalUploadAPIValue(currTotalUpload).     // 更新原始参考值
			SetTotalDownload(newTotalDownload).          // 更新永久累计值
			SetTotalDownloadAPIValue(currTotalDownload). // 更新原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	}

	return nil
}
