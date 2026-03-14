package core

import (
	"cmp"
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/smartdnsclienttop"
	"ikuai/internal/ent/smartdnsdnsquery"
	"ikuai/internal/ent/smartdnsdomaintop"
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

			// 仪表盘 最多查询客户端
			err = RecordSmartClientTop(egCtx, account, smartdnsClient)
			if err != nil {
				return err
			}

			// 仪表盘 最多查询域名
			err = RecordSmartDomainTop(egCtx, account, smartdnsClient)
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
		growthQueryCount := currQueryCount - prevCount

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
				SetQueryCountAPIValue(currQueryCount).
				SetQueryCountDailyDelta(growthQueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 计算增量
			deltaQueryCount := int64(0)
			if currQueryCount < first.QueryCountAPIValue {
				// 检测到重置（重启/内存回收/跨天）
				deltaQueryCount = currQueryCount
				slog.DebugContext(ctx,
					"检测到统计重置",
					slog.String("table", "RecordSmartDNSDailyQueryCount"),
					slog.Time("day", day),
					slog.Int64("currQueryCount", currQueryCount),
					slog.Int64("deltaQueryCount", deltaQueryCount),
				)
			} else {
				// 正常增量
				deltaQueryCount = currQueryCount - first.QueryCountAPIValue
			}
			newQueryCount := first.QueryCount + deltaQueryCount

			// 更新当天记录
			if cmp.Compare(first.QueryCount, newQueryCount) == 0 &&
				cmp.Compare(first.QueryCountAPIValue, currQueryCount) == 0 &&
				cmp.Compare(first.QueryCountDailyDelta, growthQueryCount) == 0 {
				continue
			}
			err = global.GvaEntDb.SmartDnsDnsQuery.UpdateOne(first).
				SetQueryCount(newQueryCount).
				SetQueryCountAPIValue(currQueryCount).
				SetQueryCountDailyDelta(growthQueryCount).
				Exec(ctx)
			if err != nil {
				return err
			}
		}

	}

	return nil
}

// 仪表盘 最多查询客户端
func RecordSmartClientTop(ctx context.Context, account *ent.SmartDnsAccount, smartdnsClient *smartdns.SmartDNSClient) error {

	// 获取最多查询客户端
	dailyQueryCount, err := smartdnsClient.GetClientTopList(ctx)
	if err != nil {
		return err
	}
	for _, item := range dailyQueryCount.ClientTopList {

		// 客户端IP
		clientIP := item.ClientIP
		currQueryCount := item.QueryCount
		currTimestampStart := gotime.SetCurrentMillisecondUnix(item.TimestampStart).Time
		currTimestampEnd := gotime.SetCurrentMillisecondUnix(item.TimestampEnd).Time

		// 查询客户端IP记录
		first, err := account.QueryClientTops().
			Where(smartdnsclienttop.ClientIPEQ(clientIP)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建客户端IP记录
			err = global.GvaEntDb.SmartDnsClientTop.Create().
				SetAccountID(account.ID).
				SetClientIP(clientIP).
				SetQueryCount(currQueryCount).
				SetQueryCountAPIValue(currQueryCount).
				SetTimestampStart(currTimestampStart).
				SetTimestampEnd(currTimestampEnd).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 计算增量
			deltaQueryCount := int64(0)
			if currQueryCount < first.QueryCountAPIValue {
				// 检测到重置（重启/内存回收/跨天）
				deltaQueryCount = currQueryCount
				slog.DebugContext(ctx,
					"检测到统计重置",
					slog.String("table", "RecordSmartClientTop"),
					slog.String("clientIP", clientIP),
					slog.Int64("currQueryCount", currQueryCount),
					slog.Int64("deltaQueryCount", deltaQueryCount),
				)
			} else {
				// 正常增量
				deltaQueryCount = currQueryCount - first.QueryCountAPIValue
			}
			newQueryCount := first.QueryCount + deltaQueryCount

			// 更新客户端IP记录
			if cmp.Compare(first.QueryCount, newQueryCount) == 0 &&
				cmp.Compare(first.QueryCountAPIValue, currQueryCount) == 0 &&
				first.TimestampStart.Equal(currTimestampStart) &&
				first.TimestampEnd.Equal(currTimestampEnd) {
				continue
			}
			err = global.GvaEntDb.SmartDnsClientTop.UpdateOne(first).
				SetQueryCount(newQueryCount).
				SetQueryCountAPIValue(currQueryCount).
				SetTimestampStart(currTimestampStart).
				SetTimestampEnd(currTimestampEnd).
				Exec(ctx)
			if err != nil {
				return err
			}
		}

	}

	return nil
}

// 仪表盘 最多查询域名
func RecordSmartDomainTop(ctx context.Context, account *ent.SmartDnsAccount, smartdnsClient *smartdns.SmartDNSClient) error {

	// 获取最多查询域名
	dailyQueryCount, err := smartdnsClient.GetDomainTopList(ctx)
	if err != nil {
		return err
	}
	for _, item := range dailyQueryCount.DomainTopList {

		// 域名
		domain := item.Domain
		currQueryCount := item.QueryCount
		currTimestampStart := gotime.SetCurrentMillisecondUnix(item.TimestampStart).Time
		currTimestampEnd := gotime.SetCurrentMillisecondUnix(item.TimestampEnd).Time

		// 查询域名记录
		first, err := account.QueryDomainTops().
			Where(smartdnsdomaintop.DomainEQ(domain)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建域名记录
			err = global.GvaEntDb.SmartDnsDomainTop.Create().
				SetAccountID(account.ID).
				SetDomain(domain).
				SetQueryCount(currQueryCount).
				SetQueryCountAPIValue(currQueryCount).
				SetTimestampStart(currTimestampStart).
				SetTimestampEnd(currTimestampEnd).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 计算增量
			deltaQueryCount := int64(0)
			if currQueryCount < first.QueryCountAPIValue {
				// 检测到重置（重启/内存回收/跨天）
				deltaQueryCount = currQueryCount
				slog.DebugContext(ctx,
					"检测到统计重置",
					slog.String("table", "RecordSmartDomainTop"),
					slog.String("domain", domain),
					slog.Int64("currQueryCount", currQueryCount),
					slog.Int64("deltaQueryCount", deltaQueryCount),
				)
			} else {
				// 正常增量
				deltaQueryCount = currQueryCount - first.QueryCountAPIValue
			}
			newQueryCount := first.QueryCount + deltaQueryCount

			// 更新当天记录
			if cmp.Compare(first.QueryCount, newQueryCount) == 0 &&
				cmp.Compare(first.QueryCountAPIValue, currQueryCount) == 0 &&
				first.TimestampStart.Equal(currTimestampStart) &&
				first.TimestampEnd.Equal(currTimestampEnd) {
				continue
			}
			err = global.GvaEntDb.SmartDnsDomainTop.UpdateOne(first).
				SetQueryCount(newQueryCount).
				SetQueryCountAPIValue(currQueryCount).
				SetTimestampStart(currTimestampStart).
				SetTimestampEnd(currTimestampEnd).
				Exec(ctx)
			if err != nil {
				return err
			}
		}

	}

	return nil
}
