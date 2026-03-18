package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ipv6stream"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
)

func CalcIpv6StreamAll(ctx context.Context) error {
	list, err := coreDb.Ipv6Stream.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcIpv6StreamItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcIpv6StreamItem(ctx context.Context, item *ent.Ipv6Stream) error {
	now := time.Now()

	// 初始化
	if item.TotalUploadLastTime.IsZero() || item.TotalDownloadLastTime.IsZero() {
		return coreDb.Ipv6Stream.UpdateOne(item).
			SetTotalUpload(item.TotalUploadAPIValue).
			SetTotalUploadLastMax(item.TotalUploadAPIValue).
			SetTotalUploadLastTime(now).
			SetTotalDownload(item.TotalDownloadAPIValue).
			SetTotalDownloadLastMax(item.TotalDownloadAPIValue).
			SetTotalDownloadLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	hitDelta, hitNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		item.Interface,
		monitormetricraw.MetricTypeIpv6Stream,
		monitormetricraw.SubTypeTotalUpload,
		item.TotalUploadLastTime,
		item.TotalUploadLastMax,
	)
	if err != nil {
		return err
	}
	missDelta, missNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		item.Interface,
		monitormetricraw.MetricTypeIpv6Stream,
		monitormetricraw.SubTypeTotalDownload,
		item.TotalDownloadLastTime,
		item.TotalDownloadLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.Ipv6Stream.UpdateOne(item).
		AddTotalUpload(hitDelta).
		SetTotalUploadLastMax(hitNewMax).
		SetTotalUploadLastTime(now).
		AddTotalDownload(missDelta).
		SetTotalDownloadLastMax(missNewMax).
		SetTotalDownloadLastTime(now).
		Exec(ctx)
}

func SyncIpv6StreamItem(ctx context.Context, account *ent.Account, item ikuai.IPv6LineMonitoringItem) error {

	currTotalUpload := cast.ToInt64(item.TotalUpload)
	currTotalDownload := cast.ToInt64(item.TotalDownload)

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeIpv6Stream).
		SetSubType(monitormetricraw.SubTypeTotalUpload).
		SetIdentifier(item.Interface).
		SetValue(currTotalUpload).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeIpv6Stream).
		SetSubType(monitormetricraw.SubTypeTotalDownload).
		SetIdentifier(item.Interface).
		SetValue(currTotalDownload).
		Exec(ctx)
	if err != nil {
		return err
	}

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
