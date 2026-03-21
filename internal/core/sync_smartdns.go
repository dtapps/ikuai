package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/helper/smartdns"
	"log/slog"
	"time"

	"golang.org/x/sync/errgroup"
)

func StartSyncSmartDNSOr5Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := coreDb.SmartDnsAccount.Query().
		All(ctx)
	if err != nil {
		coreLogger.ErrorContext(ctx, "查询全部账号失败",
			slog.Any("err", err),
		)
		return
	}

	// 并发
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(MaxConcurrent)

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
				coreLogger.ErrorContext(egCtx, "获取 SmartDNS 客户端失败",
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
				coreLogger.ErrorContext(egCtx, "登录失败",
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

			// 仪表盘
			err = RecordSmartDnsStatsTotal(egCtx, account, smartdnsClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取仪表盘 每日查询次数失败",
					slog.Any("err", err),
				)
			}

			// 仪表盘 每日查询次数
			err = RecordSmartDnsDailyStats(egCtx, account, smartdnsClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取仪表盘 每日查询次数失败",
					slog.Any("err", err),
				)
			}

			// 仪表盘 最多查询客户端
			err = RecordSmartDNSClientTop(egCtx, account, smartdnsClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取仪表盘 最多查询客户端失败",
					slog.Any("err", err),
				)
			}

			// 仪表盘 最多查询域名
			err = RecordSmartDNSDomainTop(egCtx, account, smartdnsClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取仪表盘 最多查询域名失败",
					slog.Any("err", err),
				)
			}

			// 仪表盘
			err = RecordSmartDnsStatsTotal(egCtx, account, smartdnsClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "同步 仪表盘 失败",
					slog.Any("err", err),
				)
			}

			return nil
		})
	}

	err = eg.Wait()
	if err != nil {
		coreLogger.ErrorContext(ctx, "并发执行失败",
			slog.Any("err", err),
		)
		return
	}
}

// 仪表盘 每日查询次数
func RecordSmartDnsDailyStats(ctx context.Context, account *ent.SmartDnsAccount, smartdnsClient *smartdns.SmartDNSClient) error {

	// 获取每日查询次数
	dailyQueryCount, err := smartdnsClient.GetDailyQueryCount(ctx)
	if err != nil {
		return err
	}
	for _, item := range dailyQueryCount.DailyQueryCount {
		err = SyncSmartDnsDailyStatsItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 每天统计 失败",
				slog.Any("err", err),
			)
		}
		err = IncreasedSmartDnsDailyStatsItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "计算增长 每天统计 失败",
				slog.Any("err", err),
			)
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
			coreLogger.ErrorContext(ctx, "同步 最多查询客户端 失败",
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
			coreLogger.ErrorContext(ctx, "同步 最多查询域名 失败",
				slog.Any("err", err),
			)
		}
	}

	return nil
}

// 仪表盘
func RecordSmartDnsStatsTotal(ctx context.Context, account *ent.SmartDnsAccount, smartdnsClient *smartdns.SmartDNSClient) error {

	// 获取仪表盘
	response, err := smartdnsClient.FetchMetrics(ctx, 1*time.Minute)
	if err != nil {
		return err
	}
	err = SyncSmartDnsStatsTotalItem(ctx, account, response)
	if err != nil {
		coreLogger.ErrorContext(ctx, "同步 仪表盘 失败",
			slog.Any("err", err),
		)
	}

	return nil
}
