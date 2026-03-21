package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/helper/adguardhome"
	"log/slog"
	"slices"
	"sort"
	"time"

	"golang.org/x/sync/errgroup"
)

func StartSyncAdGuardHomeOr5Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := coreDb.AdGuardHomeAccount.Query().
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

			// 获取 AdGuardHome 客户端
			adguardhomeClient, err := adguardhome.GetOrCreateClient(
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
				adguardhomeClient.SetTransport(coreHttpTransport.Instance(adguardhomeClient.Transport()))
			}

			// 登录
			err = adguardhomeClient.Login(egCtx)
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

			// 仪表盘 仪表盘
			err = RecordAdGuardHomeControlStats(egCtx, account, adguardhomeClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取仪表盘 仪表盘失败",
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

type DailyStat struct {
	Date                 time.Time
	DNSQueries           int64
	BlockedFiltering     int64
	ReplacedSafebrowsing int64
	ReplacedParental     int64
}

// 仪表盘 仪表盘
func RecordAdGuardHomeControlStats(ctx context.Context, account *ent.AdGuardHomeAccount, adguardhomeClient *adguardhome.AdGuardHomeClient) error {

	// 获取仪表盘
	controlStats, err := adguardhomeClient.GetControlStats(ctx)
	if err != nil {
		return err
	}

	// 总统计
	err = SyncAdGuardHomeStatsTotalItem(ctx, account, controlStats)
	if err != nil {
		coreLogger.ErrorContext(ctx, "同步 总统计 失败",
			slog.Any("err", err),
		)
	}

	// DNS 查询
	if controlStats.TimeUnits == "days" {

		dataLen := len(controlStats.DNSQueries)
		if dataLen == 0 {
			return nil
		}

		// 今天
		now := time.Now()
		//  今天 00:00:00
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

		// 1. 将原始数据转换为结构体切片，并计算日期
		// AdGuard 返回顺序：[旧, ..., 新(今天)]
		var stats []DailyStat
		for i, dnsQueries := range controlStats.DNSQueries {
			// 计算偏移量：最后一个元素是今天 (offset=0)，第一个元素是 offset = len-1
			offset := dataLen - 1 - i
			dayTime := today.AddDate(0, 0, -offset)

			stats = append(stats, DailyStat{
				Date:       dayTime,
				DNSQueries: dnsQueries,
			})
		}
		for i, blockedFiltering := range controlStats.BlockedFiltering {
			stats[i].BlockedFiltering = blockedFiltering
		}
		for i, replacedSafebrowsing := range controlStats.ReplacedSafebrowsing {
			stats[i].ReplacedSafebrowsing = replacedSafebrowsing
		}
		for i, replacedParental := range controlStats.ReplacedParental {
			stats[i].ReplacedParental = replacedParental
		}

		// 2. 【关键步骤】反转切片
		// 反转后顺序：[今天, 昨天, ..., 90天前]
		// 这样循环时 i=0 就是今天，逻辑更符合直觉
		slices.Reverse(stats)

		// 重新整理 stats 为升序 (其实上面生成时已经是升序了，无需操作)
		// 只是为了代码清晰，我们确认它是升序
		sort.Slice(stats, func(i, j int) bool {
			return stats[i].Date.Before(stats[j].Date)
		})

		for _, stat := range stats {
			err = SyncAdGuardHomeDailyStatsItem(ctx, account, stat)
			if err != nil {
				coreLogger.ErrorContext(ctx, "同步 每天统计 失败",
					slog.Any("err", err),
				)
			}
			err = IncreasedAdGuardHomeDailyStatsItem(ctx, account, stat)
			if err != nil {
				coreLogger.ErrorContext(ctx, "计算增长 每天统计 失败",
					slog.Any("err", err),
				)
			}
		}
	}

	// 客户端排行
	for _, item := range controlStats.TopClients {
		for clientIP, currCount := range item {
			err = SyncAdGuardHomeClientTopItem(ctx, account, clientIP, currCount)
			if err != nil {
				coreLogger.ErrorContext(ctx, "同步 客户端排行 失败",
					slog.Any("err", err),
				)
			}
		}
	}

	// 请求域名排行
	for _, item := range controlStats.TopQueriedDomains {
		for domain, currCount := range item {
			err = SyncAdGuardHomeDomainTopItem(ctx, account, domain, currCount)
			if err != nil {
				coreLogger.ErrorContext(ctx, "同步 请求域名排行 失败",
					slog.Any("err", err),
				)
			}
		}
	}

	return nil
}
