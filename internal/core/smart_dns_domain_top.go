package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/ent/smartdnsdomaintop"
	"ikuai/internal/helper/smartdns"
	"time"
)

func CalcSmartDnsDomainTopAll(ctx context.Context) error {
	list, err := coreDb.SmartDnsDomainTop.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcSmartDnsDomainTopItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcSmartDnsDomainTopItem(ctx context.Context, item *ent.SmartDnsDomainTop) error {
	now := time.Now()

	identifier := item.Domain
	metricType := monitormetricraw.MetricTypeSmartDnsDomainTop

	// 初始化
	if item.CountLastTime.IsZero() {
		return coreDb.SmartDnsDomainTop.UpdateOne(item).
			SetCount(item.CountAPIValue).
			SetCountLastMax(item.CountAPIValue).
			SetCountLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	countDelta, countNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeCount,
		item.CountLastTime,
		item.CountLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.SmartDnsDomainTop.UpdateOne(item).
		AddCount(countDelta).
		SetCountLastMax(countNewMax).
		SetCountLastTime(now).
		Exec(ctx)
}

func SyncSmartDnsDomainTopItem(ctx context.Context, account *ent.SmartDnsAccount, item smartdns.DomainTopListItem) error {

	// 域名
	domain := item.Domain
	currQueryCount := item.QueryCount

	identifier := item.Domain
	metricType := monitormetricraw.MetricTypeSmartDnsDomainTop

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeCount).
		SetIdentifier(identifier).
		SetValue(currQueryCount).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryDomainTops().
		Where(smartdnsdomaintop.DomainEQ(domain)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.SmartDnsDomainTop.Create().
			SetAccountID(account.ID).
			SetDomain(domain).
			SetCountAPIValue(currQueryCount).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currQueryCount != first.CountAPIValue {
			err = coreDb.SmartDnsDomainTop.UpdateOne(first).
				SetCountAPIValue(currQueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
