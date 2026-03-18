package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/smartdnsdnsquery"
	"ikuai/internal/global"
	"ikuai/internal/helper/smartdns"
	"log/slog"

	"go.dtapp.net/library/utils/gotime"
	"golang.org/x/sync/errgroup"
)

func StartSyncSmartDNSOr5Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.SmartDnsAccount.Query().
		All(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "查询全部账号失败",
			slog.Any("err", err),
		)
		return
	}

	// 并发
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(10) // 最多 10 个并发

	for _, itemAccount := range accountAll {
		account := itemAccount
		eg.Go(func() error {

			// 获取 SmartDNS 客户端
			smartdnsClient, err := smartdns.GetOrCreateClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				slog.ErrorContext(egCtx, "获取 SmartDNS 客户端失败",
					slog.Any("err", err),
				)
				return err
			}

			// 判断是否设置了 coreHttpTransport
			if coreHttpTransport != nil {
				smartdnsClient.SetTransport(coreHttpTransport.Instance(smartdnsClient.Transport()))
			}

			// 登录
			err = smartdnsClient.Login(egCtx)
			if err != nil {
				slog.ErrorContext(egCtx, "登录失败",
					slog.Any("err", err),
				)
				// 更新账号状态为 不在线
				_ = account.Update().
					SetIsOnline(false).
					Exec(ctx)
				return err
			} else {
				// 更新账号状态为 在线
				_ = account.Update().
					SetIsOnline(true).
					Exec(ctx)
			}

			// 仪表盘 每日查询次数
			err = RecordSmartDNSDailyQueryCount(egCtx, account, smartdnsClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取仪表盘 每日查询次数失败",
					slog.Any("err", err),
				)
			}

			// 仪表盘 最多查询客户端
			err = RecordSmartDNSClientTop(egCtx, account, smartdnsClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取仪表盘 最多查询客户端失败",
					slog.Any("err", err),
				)
			}

			// 仪表盘 最多查询域名
			err = RecordSmartDNSDomainTop(egCtx, account, smartdnsClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取仪表盘 最多查询域名失败",
					slog.Any("err", err),
				)
			}

			return nil
		})
	}

	err = eg.Wait()
	if err != nil {
		slog.ErrorContext(ctx, "并发执行失败",
			slog.Any("err", err),
		)
		return
	}
}

// 仪表盘 每日查询次数
func RecordSmartDNSDailyQueryCount(ctx context.Context, account *ent.SmartDnsAccount, smartdnsClient *smartdns.SmartDNSClient) error {

	// 获取每日查询次数
	dailyQueryCount, err := smartdnsClient.GetDailyQueryCount(ctx)
	if err != nil {
		return err
	}
	for _, item := range dailyQueryCount.DailyQueryCount {
		err = SyncSmartDnsDnsQueryItem(ctx, account, item)
		if err != nil {
			slog.ErrorContext(ctx, "同步每日查询次数失败",
				slog.Any("err", err),
			)
		}
	}
	for _, item := range dailyQueryCount.DailyQueryCount {

		// 日期
		day := gotime.SetCurrentParse(item.Day).Time
		currQueryCount := item.QueryCount

		// 查询前一天记录，计算增长
		prevDay := day.AddDate(0, 0, -1)
		var prevQueryCount int64 = 0
		prev, err := account.QueryDNSQueries().
			Where(smartdnsdnsquery.DateEQ(prevDay)).
			Select(
				smartdnsdnsquery.FieldQueryCountAPIValue,
			).
			First(ctx)
		if err == nil {
			prevQueryCount = prev.QueryCountAPIValue
		}
		dailyDeltaQueryCount := currQueryCount - prevQueryCount

		// 查询记录
		first, err := account.QueryDNSQueries().
			Where(smartdnsdnsquery.DateEQ(day)).
			First(ctx)
		if err == nil {
			// 更新记录
			if dailyDeltaQueryCount != first.QueryCountDailyDelta {
				err = global.GvaEntDb.SmartDnsDnsQuery.UpdateOne(first).
					SetQueryCountDailyDelta(dailyDeltaQueryCount).
					Exec(ctx)
				if err != nil {
					return err
				}
			}
		}

	}

	return nil
}

// 仪表盘 最多查询客户端
func RecordSmartDNSClientTop(ctx context.Context, account *ent.SmartDnsAccount, smartdnsClient *smartdns.SmartDNSClient) error {

	// 获取最多查询客户端
	dailyQueryCount, err := smartdnsClient.GetClientTopList(ctx)
	if err != nil {
		return err
	}
	for _, item := range dailyQueryCount.ClientTopList {
		err = SyncSmartDnsClientTopItem(ctx, account, item)
		if err != nil {
			slog.ErrorContext(ctx, "同步最多查询客户端失败",
				slog.Any("err", err),
			)
		}
	}

	return nil
}

// 仪表盘 最多查询域名
func RecordSmartDNSDomainTop(ctx context.Context, account *ent.SmartDnsAccount, smartdnsClient *smartdns.SmartDNSClient) error {

	// 获取最多查询域名
	dailyQueryCount, err := smartdnsClient.GetDomainTopList(ctx)
	if err != nil {
		return err
	}
	for _, item := range dailyQueryCount.DomainTopList {
		err = SyncSmartDnsDomainTopItem(ctx, account, item)
		if err != nil {
			slog.ErrorContext(ctx, "同步最多查询域名失败",
				slog.Any("err", err),
			)
		}
	}

	return nil
}
