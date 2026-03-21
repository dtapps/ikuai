package core

import (
	"context"
	"fmt"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/helper/adguardhome"
	"time"
)

func CalcAdGuardHomeStatsTotalAll(ctx context.Context) error {
	list, err := coreDb.AdGuardHomeStatsTotal.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcAdGuardHomeStatsTotalItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcAdGuardHomeStatsTotalItem(ctx context.Context, item *ent.AdGuardHomeStatsTotal) error {
	now := time.Now()

	identifier := fmt.Sprintf("%d", item.AccountID)
	metricType := monitormetricraw.MetricTypeAdGuardHomeStatsTotal

	// 初始化
	if item.DNSQueriesLastTime.IsZero() || item.BlockedFilteringLastTime.IsZero() || item.ReplacedSafebrowsingLastTime.IsZero() || item.ReplacedParentalLastTime.IsZero() || item.ReplacedSafesearchLastTime.IsZero() {
		return coreDb.AdGuardHomeStatsTotal.UpdateOne(item).
			SetDNSQueries(item.DNSQueriesAPIValue).
			SetDNSQueriesLastMax(item.DNSQueriesAPIValue).
			SetDNSQueriesLastTime(now).
			SetBlockedFiltering(item.BlockedFilteringAPIValue).
			SetBlockedFilteringLastMax(item.BlockedFilteringAPIValue).
			SetBlockedFilteringLastTime(now).
			SetReplacedSafebrowsing(item.ReplacedSafebrowsingAPIValue).
			SetReplacedSafebrowsingLastMax(item.ReplacedSafebrowsingAPIValue).
			SetReplacedSafebrowsingLastTime(now).
			SetReplacedParental(item.ReplacedParentalAPIValue).
			SetReplacedParentalLastMax(item.ReplacedParentalAPIValue).
			SetReplacedParentalLastTime(now).
			SetReplacedSafesearch(item.ReplacedSafesearchAPIValue).
			SetReplacedSafesearchLastMax(item.ReplacedSafesearchAPIValue).
			SetReplacedSafesearchLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	dnsQueriesDelta, dnsQueriesNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeDNSQueries,
		item.DNSQueriesLastTime,
		item.DNSQueriesLastMax,
	)
	if err != nil {
		return err
	}
	blockedFilteringDelta, blockedFilteringNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeBlockedFiltering,
		item.BlockedFilteringLastTime,
		item.BlockedFilteringLastMax,
	)
	if err != nil {
		return err
	}
	replacedSafebrowsingDelta, replacedSafebrowsingNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeReplacedSafebrowsing,
		item.ReplacedSafebrowsingLastTime,
		item.ReplacedSafebrowsingLastMax,
	)
	if err != nil {
		return err
	}
	replacedParentalDelta, replacedParentalNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeReplacedParental,
		item.ReplacedParentalLastTime,
		item.ReplacedParentalLastMax,
	)
	if err != nil {
		return err
	}
	replacedSafesearchDelta, replacedSafesearchNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeReplacedSafesearch,
		item.ReplacedSafesearchLastTime,
		item.ReplacedSafesearchLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.AdGuardHomeStatsTotal.UpdateOne(item).
		AddDNSQueries(dnsQueriesDelta).
		SetDNSQueriesLastMax(dnsQueriesNewMax).
		SetDNSQueriesLastTime(now).
		AddBlockedFiltering(blockedFilteringDelta).
		SetBlockedFilteringLastMax(blockedFilteringNewMax).
		SetBlockedFilteringLastTime(now).
		AddReplacedSafebrowsing(replacedSafebrowsingDelta).
		SetReplacedSafebrowsingLastMax(replacedSafebrowsingNewMax).
		SetReplacedSafebrowsingLastTime(now).
		AddReplacedParental(replacedParentalDelta).
		SetReplacedParentalLastMax(replacedParentalNewMax).
		SetReplacedParentalLastTime(now).
		AddReplacedSafesearch(replacedSafesearchDelta).
		SetReplacedSafesearchLastMax(replacedSafesearchNewMax).
		SetReplacedSafesearchLastTime(now).
		Exec(ctx)
}

func SyncAdGuardHomeStatsTotalItem(ctx context.Context, account *ent.AdGuardHomeAccount, item *adguardhome.ControlStats) error {

	currDNSQueries := item.NumDNSQueries
	currBlockedFiltering := item.NumBlockedFiltering
	currReplacedSafebrowsing := item.NumReplacedSafebrowsing
	currReplacedParental := item.NumReplacedParental
	currReplacedSafesearch := item.NumReplacedSafesearch

	identifier := fmt.Sprintf("%d", account.ID)
	metricType := monitormetricraw.MetricTypeAdGuardHomeStatsTotal

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeDNSQueries).
		SetIdentifier(identifier).
		SetValue(float64(currDNSQueries)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeBlockedFiltering).
		SetIdentifier(identifier).
		SetValue(float64(currBlockedFiltering)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeReplacedSafebrowsing).
		SetIdentifier(identifier).
		SetValue(float64(currReplacedSafebrowsing)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeReplacedParental).
		SetIdentifier(identifier).
		SetValue(float64(currReplacedParental)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeReplacedSafesearch).
		SetIdentifier(identifier).
		SetValue(float64(currReplacedSafesearch)).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryStatsTotal().
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.AdGuardHomeStatsTotal.Create().
			SetAccountID(account.ID).
			SetDNSQueriesAPIValue(currDNSQueries).
			SetBlockedFilteringAPIValue(currBlockedFiltering).
			SetReplacedSafebrowsingAPIValue(currReplacedSafebrowsing).
			SetReplacedParentalAPIValue(currReplacedParental).
			SetReplacedSafesearchAPIValue(currReplacedSafesearch).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		if currDNSQueries != first.DNSQueriesAPIValue || currBlockedFiltering != first.BlockedFilteringAPIValue || currReplacedSafebrowsing != first.ReplacedSafebrowsingAPIValue || currReplacedParental != first.ReplacedParentalAPIValue || currReplacedSafesearch != first.ReplacedSafesearchAPIValue {
			err = first.Update().
				SetDNSQueriesAPIValue(currDNSQueries).
				SetBlockedFilteringAPIValue(currBlockedFiltering).
				SetReplacedSafebrowsingAPIValue(currReplacedSafebrowsing).
				SetReplacedParentalAPIValue(currReplacedParental).
				SetReplacedSafesearchAPIValue(currReplacedSafesearch).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
