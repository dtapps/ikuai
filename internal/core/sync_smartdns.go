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

		day := gotime.SetCurrentParse(item.Day).Time

		// 查询
		first, err := account.QueryDNSQueries().
			Where(smartdnsdnsquery.DateEQ(day)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.SmartDnsDnsQuery.Create().
				SetAccountID(account.ID).
				SetDate(day).
				SetQueryCount(item.QueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {
			// 更新
			if cmp.Compare(first.QueryCount, item.QueryCount) == 0 {
				continue
			}
			err = global.GvaEntDb.SmartDnsDnsQuery.UpdateOne(first).
				SetQueryCount(item.QueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}

	}

	return nil
}
