package core

import (
	"cmp"
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/smartdnsdnsquery"
	"ikuai/internal/global"
	"ikuai/internal/helper/smartdns"
	"log/slog"

	"go.dtapp.net/library/utils/gotime"
	"golang.org/x/sync/errgroup"
)

func StartSyncSmartDNSOr15Minute(ctx context.Context) (err error) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.SmartDnsAccount.Query().
		All(ctx)
	if err != nil {
		return err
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
				return err
			}

			return nil
		})
	}

	if err = eg.Wait(); err != nil {
		return err
	}

	return nil
}

// 仪表盘 每日查询次数
func RecordSmartDNSDailyQueryCount(ctx context.Context, account *ent.SmartDnsAccount, smartdnsClient *smartdns.SmartDNSClient) error {

	// 获取每日查询次数
	dailyQueryCount, err := smartdnsClient.GetDailyQueryCount(ctx)
	if err != nil {
		return err
	}
	for _, item := range dailyQueryCount.DailyQueryCount {

		// 日期
		day := gotime.SetCurrentParse(item.Day).Time
		currQueryCount := item.QueryCount

		// 查前一天记录，计算增长
		prevDay := day.AddDate(0, 0, -1)
		prev, err := account.QueryDNSQueries().
			Where(smartdnsdnsquery.DateEQ(prevDay)).
			Select(smartdnsdnsquery.FieldQueryCount).
			First(ctx)

		var prevCount int64 = 0
		if err == nil {
			prevCount = prev.QueryCount
		}
		growth := currQueryCount - prevCount

		// 查询当天记录
		first, err := account.QueryDNSQueries().
			Where(smartdnsdnsquery.DateEQ(day)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建当天记录
			err = global.GvaEntDb.SmartDnsDnsQuery.Create().
				SetAccountID(account.ID).
				SetDate(day).
				SetQueryCount(currQueryCount).
				SetLastqueryCount(currQueryCount).
				SetDailyGrowth(growth).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 计算增量
			deltaQueryCount := int64(0)
			if currQueryCount < first.LastqueryCount {
				// 检测到重置（重启/内存回收/跨天）
				deltaQueryCount = currQueryCount
			} else {
				// 正常增量
				deltaQueryCount = currQueryCount - first.LastqueryCount
			}
			newQueryCount := first.QueryCount + deltaQueryCount

			// 更新当天记录
			if cmp.Compare(first.QueryCount, newQueryCount) == 0 &&
				cmp.Compare(first.LastqueryCount, currQueryCount) == 0 &&
				cmp.Compare(first.DailyGrowth, growth) == 0 {
				continue
			}
			err = global.GvaEntDb.SmartDnsDnsQuery.UpdateOne(first).
				SetQueryCount(newQueryCount).
				SetLastqueryCount(currQueryCount).
				SetDailyGrowth(growth).
				Exec(ctx)
			if err != nil {
				return err
			}
		}

	}

	return nil
}
