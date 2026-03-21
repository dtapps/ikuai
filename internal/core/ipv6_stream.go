package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaiipv6stream"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
)

func CalcIkuaiIpv6StreamAll(ctx context.Context) error {
	list, err := coreDb.IkuaiIpv6Stream.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcIkuaiIpv6StreamItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcIkuaiIpv6StreamItem(ctx context.Context, item *ent.IkuaiIpv6Stream) error {
	now := time.Now()

	identifier := item.Interface
	metricType := monitormetricraw.MetricTypeIkuaiIpv6Stream

	// 初始化
	if item.TotalUploadLastTime.IsZero() || item.TotalDownloadLastTime.IsZero() {
		return coreDb.IkuaiIpv6Stream.UpdateOne(item).
			SetTotalUpload(item.TotalUploadAPIValue).
			SetTotalUploadLastMax(item.TotalUploadAPIValue).
			SetTotalUploadLastTime(now).
			SetTotalDownload(item.TotalDownloadAPIValue).
			SetTotalDownloadLastMax(item.TotalDownloadAPIValue).
			SetTotalDownloadLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	totalUploadDelta, totalUploadNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTotalUpload,
		item.TotalUploadLastTime,
		item.TotalUploadLastMax,
	)
	if err != nil {
		return err
	}
	totalDownloadDelta, totalDownloadNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTotalDownload,
		item.TotalDownloadLastTime,
		item.TotalDownloadLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.IkuaiIpv6Stream.UpdateOne(item).
		AddTotalUpload(totalUploadDelta).
		SetTotalUploadLastMax(totalUploadNewMax).
		SetTotalUploadLastTime(now).
		AddTotalDownload(totalDownloadDelta).
		SetTotalDownloadLastMax(totalDownloadNewMax).
		SetTotalDownloadLastTime(now).
		Exec(ctx)
}

func SyncIkuaiIpv6StreamItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.IPv6LineMonitoringItem) error {

	currTotalUpload := cast.ToInt64(item.TotalUpload)
	currTotalDownload := cast.ToInt64(item.TotalDownload)

	identifier := item.Interface
	metricType := monitormetricraw.MetricTypeIkuaiIpv6Stream

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTotalUpload).
		SetIdentifier(identifier).
		SetValue(float64(currTotalUpload)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTotalDownload).
		SetIdentifier(identifier).
		SetValue(float64(currTotalDownload)).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryIpv6Streams().
		Where(ikuaiipv6stream.InterfaceEQ(item.Interface)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.IkuaiIpv6Stream.Create().
			SetAccountID(account.ID).
			SetInterface(item.Interface).
			SetTotalUploadAPIValue(currTotalUpload).
			SetTotalDownloadAPIValue(currTotalDownload).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currTotalUpload != first.TotalUploadAPIValue || currTotalDownload != first.TotalDownloadAPIValue {
			err = first.Update().
				SetTotalUploadAPIValue(currTotalUpload).
				SetTotalDownloadAPIValue(currTotalDownload).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
