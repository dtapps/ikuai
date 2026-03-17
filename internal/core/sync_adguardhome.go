package core

import (
	"cmp"
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/adguardhomeclienttop"
	"ikuai/internal/ent/adguardhomednsquery"
	"ikuai/internal/ent/adguardhomedomaintop"
	"ikuai/internal/global"
	"ikuai/internal/helper/adguardhome"
	"log/slog"
	"slices"
	"sort"
	"time"

	"golang.org/x/sync/errgroup"
)

func StartSyncAdGuardHomeOr5Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.AdGuardHomeAccount.Query().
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

			// 获取 AdGuardHome 客户端
			adguardhomeClient, err := adguardhome.GetOrCreateClient(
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
				adguardhomeClient.SetTransport(coreHttpTransport.Instance(adguardhomeClient.Transport()))
			}

			// 登录
			err = adguardhomeClient.Login(egCtx)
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

			// 仪表盘 仪表盘
			err = RecordAdGuardHomeControlStats(egCtx, account, adguardhomeClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取仪表盘 仪表盘失败",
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

type DailyStat struct {
	Date  time.Time
	Count int64
}

// 仪表盘 仪表盘
func RecordAdGuardHomeControlStats(ctx context.Context, account *ent.AdGuardHomeAccount, adguardhomeClient *adguardhome.AdGuardHomeClient) error {

	// 获取仪表盘
	controlStats, err := adguardhomeClient.GetControlStats(ctx)
	if err != nil {
		return err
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
		for i, count := range controlStats.DNSQueries {
			// 计算偏移量：最后一个元素是今天 (offset=0)，第一个元素是 offset = len-1
			offset := dataLen - 1 - i
			dayTime := today.AddDate(0, 0, -offset)

			stats = append(stats, DailyStat{
				Date:  dayTime,
				Count: count,
			})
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

			// 日期
			day := stat.Date
			currCount := stat.Count

			// 查询当天记录
			first, err := account.QueryDNSQueries().
				Where(adguardhomednsquery.DateEQ(day)).
				First(ctx)
			if err != nil {
				if !ent.IsNotFound(err) {
					return err
				}
				// 创建当天记录
				err = global.GvaEntDb.AdGuardHomeDnsQuery.Create().
					SetAccountID(account.ID).
					SetDate(day).
					SetCount(currCount).
					SetCountAPIValue(currCount).
					Exec(ctx)
				if err != nil {
					return err
				}
			} else {

				// 计算增量
				deltaCount := int64(0)
				if currCount < first.CountAPIValue {
					// 检测到重置（重启/内存回收/跨天）
					deltaCount = currCount
				} else {
					// 正常增量
					deltaCount = currCount - first.CountAPIValue
				}
				newCount := first.Count + deltaCount

				// 更新当天记录
				if cmp.Compare(first.Count, newCount) == 0 &&
					cmp.Compare(first.CountAPIValue, currCount) == 0 {
					continue
				}
				err = global.GvaEntDb.AdGuardHomeDnsQuery.UpdateOne(first).
					SetCount(newCount).
					SetCountAPIValue(currCount).
					Exec(ctx)
				if err != nil {
					return err
				}
			}

		}
		for _, stat := range stats {

			// 日期
			day := stat.Date
			currCount := stat.Count

			// 查询前一天记录，计算增长
			prevDay := day.AddDate(0, 0, -1)
			var prevCount int64 = 0
			prev, err := account.QueryDNSQueries().
				Where(adguardhomednsquery.DateEQ(prevDay)).
				Select(
					adguardhomednsquery.FieldCount,
				).
				First(ctx)
			if err == nil {
				prevCount = prev.Count
			}
			dailyDeltaCount := currCount - prevCount

			// 查询记录
			first, err := account.QueryDNSQueries().
				Where(adguardhomednsquery.DateEQ(day)).
				First(ctx)
			if err == nil {
				// 更新记录
				if cmp.Compare(first.CountDailyDelta, dailyDeltaCount) == 0 {
					continue
				}
				err = global.GvaEntDb.AdGuardHomeDnsQuery.UpdateOne(first).
					SetCountDailyDelta(dailyDeltaCount).
					Exec(ctx)
				if err != nil {
					return err
				}
			}

		}
	}

	// 客户端排行
	for _, item := range controlStats.TopClients {
		for clientIP, currCount := range item {

			// 查询客户端IP记录
			first, err := account.QueryClientTops().
				Where(adguardhomeclienttop.ClientIPEQ(clientIP)).
				First(ctx)
			if err != nil {
				if !ent.IsNotFound(err) {
					return err
				}
				// 创建客户端IP记录
				err = global.GvaEntDb.AdGuardHomeClientTop.Create().
					SetAccountID(account.ID).
					SetClientIP(clientIP).
					SetCount(currCount).
					SetCountAPIValue(currCount).
					Exec(ctx)
				if err != nil {
					return err
				}
			} else {

				// 计算增量
				deltaCount := int64(0)
				if currCount < first.CountAPIValue {
					// 检测到重置（重启/内存回收/跨天）
					deltaCount = currCount
				} else {
					// 正常增量
					deltaCount = currCount - first.CountAPIValue
				}
				newCount := first.Count + deltaCount

				// 更新客户端IP记录
				if cmp.Compare(first.Count, newCount) == 0 &&
					cmp.Compare(first.CountAPIValue, currCount) == 0 {
					continue
				}
				err = global.GvaEntDb.AdGuardHomeClientTop.UpdateOne(first).
					SetCount(newCount).
					SetCountAPIValue(currCount).
					Exec(ctx)
				if err != nil {
					return err
				}
			}
		}
	}

	// 请求域名排行
	for _, item := range controlStats.TopQueriedDomains {
		for domain, currCount := range item {

			// 查询域名记录
			first, err := account.QueryDomainTops().
				Where(adguardhomedomaintop.DomainEQ(domain)).
				First(ctx)
			if err != nil {
				if !ent.IsNotFound(err) {
					return err
				}
				// 创建域名记录
				err = global.GvaEntDb.AdGuardHomeDomainTop.Create().
					SetAccountID(account.ID).
					SetDomain(domain).
					SetCount(currCount).
					SetCountAPIValue(currCount).
					Exec(ctx)
				if err != nil {
					return err
				}
			} else {

				// 计算增量
				deltaCount := int64(0)
				if currCount < first.CountAPIValue {
					// 检测到重置（重启/内存回收/跨天）
					deltaCount = currCount
				} else {
					// 正常增量
					deltaCount = currCount - first.CountAPIValue
				}
				newCount := first.Count + deltaCount

				// 更新当天记录
				if cmp.Compare(first.Count, newCount) == 0 &&
					cmp.Compare(first.CountAPIValue, currCount) == 0 {
					continue
				}
				err = global.GvaEntDb.AdGuardHomeDomainTop.UpdateOne(first).
					SetCount(newCount).
					SetCountAPIValue(currCount).
					Exec(ctx)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}
