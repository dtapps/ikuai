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

	// 初始化
	if item.LastTime.IsZero() {
		return coreDb.SmartDnsDomainTop.UpdateOne(item).
			SetLastMax(item.QueryCountAPIValue).
			SetLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	delta, newMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		item.Domain,
		monitormetricraw.MetricTypeSmartDnsDomainTop,
		item.LastTime,
		item.LastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.SmartDnsDomainTop.UpdateOne(item).
		AddQueryCount(delta).
		SetLastMax(newMax).
		SetLastTime(now).
		Exec(ctx)
}

func SyncSmartDnsDomainTopItem(ctx context.Context, account *ent.SmartDnsAccount, item smartdns.DomainTopListItem) error {

	// 域名
	domain := item.Domain
	currQueryCount := item.QueryCount

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(monitormetricraw.MetricTypeSmartDnsDomainTop).
		SetSubType(monitormetricraw.SubTypeQueryCount).
		SetIdentifier(domain).
		SetValue(currQueryCount).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询域名记录
	first, err := account.QueryDomainTops().
		Where(smartdnsdomaintop.DomainEQ(domain)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建域名记录
		err = coreDb.SmartDnsDomainTop.Create().
			SetAccountID(account.ID).
			SetDomain(domain).
			SetQueryCountAPIValue(currQueryCount).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新域名记录
		if currQueryCount != first.QueryCountAPIValue {
			err = coreDb.SmartDnsDomainTop.UpdateOne(first).
				SetQueryCountAPIValue(currQueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
