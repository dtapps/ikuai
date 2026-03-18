package core

import (
	"cmp"
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/dnsdnscache"
	"ikuai/internal/ent/homepagewanstat"
	"ikuai/internal/ent/ipv6stream"
	"ikuai/internal/ent/monitorappflowproto3list"
	"ikuai/internal/ent/monitorifaceifacestream"
	"ikuai/internal/ent/monitorlanip"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/ent/monitorsystemconnnum"
	"ikuai/internal/ent/monitorsystemonterminal"
	"ikuai/internal/ent/monitorsystemratestat"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"
	"ikuai/internal/types"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
	"golang.org/x/sync/errgroup"
)

func StartSyncIkuaiOr3Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.Account.Query().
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

			// 获取爱快客户端
			ikuaiClient, err := ikuai.GetOrCreateClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				slog.ErrorContext(egCtx, "获取爱快客户端失败",
					slog.Any("err", err),
				)
				return err
			}

			// 判断是否设置了 coreHttpTransport
			if coreHttpTransport != nil {
				ikuaiClient.SetTransport(coreHttpTransport.Instance(ikuaiClient.Transport()))
			}

			// 登录
			err = ikuaiClient.Login(egCtx)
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

			// 监控中心 终端监控
			err = RecordIkuaiMonitorLanip(egCtx, account, ikuaiClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取监控中心 终端监控失败",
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

func StartSyncIkuaiOr5Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.Account.Query().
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

			// 获取爱快客户端
			ikuaiClient, err := ikuai.GetOrCreateClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				slog.ErrorContext(egCtx, "获取爱快客户端失败",
					slog.Any("err", err),
				)
				return err
			}

			// 判断是否设置了 coreHttpTransport
			if coreHttpTransport != nil {
				ikuaiClient.SetTransport(coreHttpTransport.Instance(ikuaiClient.Transport()))
			}

			// 登录
			err = ikuaiClient.Login(egCtx)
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

			// 监控中心 行为洞察 协议列表
			err = RecordIkuaiMonitorAppFlowProto3List(egCtx, account, ikuaiClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取监控中心 行为洞察 协议列表失败",
					slog.Any("err", err),
				)
			}

			// 网络配置 DNS服务
			err = RecordIkuaiDNSCache(egCtx, account, ikuaiClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取网络配置 DNS服务失败",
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

func StartSyncIkuaiOr5MinuteDetection(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.Account.Query().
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

			// 获取爱快客户端
			ikuaiClient, err := ikuai.GetOrCreateClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				slog.ErrorContext(egCtx, "获取爱快客户端失败",
					slog.Any("err", err),
				)
				return err
			}

			// 判断是否设置了 coreHttpTransport
			if coreHttpTransport != nil {
				ikuaiClient.SetTransport(coreHttpTransport.Instance(ikuaiClient.Transport()))
			}

			// 登录
			err = ikuaiClient.Login(egCtx)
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

			// 网络配置 内外网设置 IPv6设置 内网设置
			ipv6LanData, err := ikuaiClient.GetIpv6LanDataAndLanTotal(egCtx)
			if err != nil {
				slog.ErrorContext(egCtx, "获取网络配置 内外网设置 IPv6设置 内网设置失败",
					slog.Any("err", err),
				)
			}

			for _, item := range ipv6LanData.LanData {

				slog.InfoContext(ctx, "检测",
					slog.Int64("id", item.ID),
					slog.String("ipv6_addr", item.Ipv6Addr),
					slog.String("enabled", item.Enabled),
				)

				// 判断 ipv6_addr 是否为空
				if len(item.Ipv6Addr) == 0 {
					// 可能异常了

					// 判断是否已启用
					if item.Enabled == "yes" {
						slog.InfoContext(ctx, "已启用, 尝试停用",
							slog.Int64("id", item.ID),
						)
						// 停用
						err = ikuaiClient.GetIpv6LanDataAndLanTotalDisabled(ctx, item.ID)
						if err != nil {
							slog.ErrorContext(ctx, "停用失败",
								slog.Any("err", err),
							)
							return err
						}
					}

					slog.InfoContext(ctx, "未启用, 尝试启用",
						slog.Int64("id", item.ID),
					)

					// 启用
					err = ikuaiClient.GetIpv6LanDataAndLanTotalEnabled(ctx, item.ID)
					if err != nil {
						slog.ErrorContext(ctx, "启用失败",
							slog.Any("err", err),
						)
						return err
					}

				}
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

func StartSyncIkuaiOr15Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.Account.Query().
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

			// 获取爱快客户端
			ikuaiClient, err := ikuai.GetOrCreateClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				slog.ErrorContext(egCtx, "获取爱快客户端失败",
					slog.Any("err", err),
				)
				return err
			}

			// 判断是否设置了 coreHttpTransport
			if coreHttpTransport != nil {
				ikuaiClient.SetTransport(coreHttpTransport.Instance(ikuaiClient.Transport()))
			}

			// 登录
			err = ikuaiClient.Login(egCtx)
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

			// 系统概览 WAN信息
			err = RecordHomepageWanStat(egCtx, account, ikuaiClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取系统概览 WAN信息失败",
					slog.Any("err", err),
				)
			}

			// 监控中心 线路监控 线路监控
			err = RecordMonitorIfaceIfaceStream(egCtx, account, ikuaiClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取监控中心 线路监控 线路监控失败",
					slog.Any("err", err),
				)
			}

			// 监控中心 线路监控 IPv6线路详情
			err = RecordIpv6Stream(egCtx, account, ikuaiClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取监控中心 线路监控 IPv6线路详情失败",
					slog.Any("err", err),
				)
			}

			// 监控中心 负载监控
			err = RecordMonitorSystem(egCtx, account, ikuaiClient)
			if err != nil {
				slog.ErrorContext(egCtx, "获取监控中心 负载监控失败",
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

// 系统概览 WAN信息
func RecordHomepageWanStat(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// 获取WAN列表
	wanList, err := ikuaiClient.GetWANList(ctx)
	if err != nil {
		return err
	}
	for _, item := range wanList.Interface {
		if len(item) == 0 {
			continue
		}

		wanName := item[0]

		// 获取WAN信息
		wanInfo, err := ikuaiClient.GetWANInfo(ctx, wanName)
		if err != nil {
			return err
		}

		currRtt := cast.ToFloat64(wanInfo.WanStat.Rtt)
		currTotal := wanInfo.WanStat.Total

		// 查询
		first, err := account.QueryHomepageWanStats().
			Where(homepagewanstat.InterfaceEQ(wanInfo.WanStat.Interface)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.HomepageWanStat.Create().
				SetAccountID(account.ID).
				SetInterface(wanInfo.WanStat.Interface).
				SetParentInterface(wanInfo.WanStat.ParentInterface).
				SetIPAddr(wanInfo.WanStat.IpAddr).
				SetGateway(wanInfo.WanStat.Gateway).
				SetInternet(wanInfo.WanStat.Internet).
				SetAutoSwitch(wanInfo.WanStat.AutoSwitch).
				SetResult(wanInfo.WanStat.Result).
				SetErrmsg(wanInfo.WanStat.Errmsg).
				SetComment(wanInfo.WanStat.Comment).
				SetIsp(wanInfo.WanStat.Isp).
				SetRtt(currRtt).
				SetTotal(currTotal).         // 记录永久累计值
				SetTotalAPIValue(currTotal). // 记录原始参考值
				Exec(ctx)
			if err != nil {
				return err
			}
			continue
		}

		// 计算增量
		var deltaTotal int64
		if currTotal < first.TotalAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotal = currTotal
		} else {
			// 正常增量
			deltaTotal = currTotal - first.TotalAPIValue
		}

		newTotal := first.Total + deltaTotal

		// 更新
		err = global.GvaEntDb.HomepageWanStat.UpdateOne(first).
			SetParentInterface(wanInfo.WanStat.ParentInterface).
			SetIPAddr(wanInfo.WanStat.IpAddr).
			SetGateway(wanInfo.WanStat.Gateway).
			SetInternet(wanInfo.WanStat.Internet).
			SetAutoSwitch(wanInfo.WanStat.AutoSwitch).
			SetResult(wanInfo.WanStat.Result).
			SetErrmsg(wanInfo.WanStat.Errmsg).
			SetComment(wanInfo.WanStat.Comment).
			SetIsp(wanInfo.WanStat.Isp).
			SetRtt(currRtt).
			SetTotal(newTotal).          // 更新永久累计值
			SetTotalAPIValue(currTotal). // 更新原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	}

	return nil
}

// 监控中心 线路监控 线路监控
func RecordMonitorIfaceIfaceStream(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// 线路监控
	lineMonitoring, err := ikuaiClient.GetLineMonitoring(ctx)
	if err != nil {
		return err
	}
	for _, item := range lineMonitoring.IfaceStream {

		currTotalUp := cast.ToInt64(item.TotalUp)
		currTotalDown := cast.ToInt64(item.TotalDown)

		// 查询
		first, err := account.QueryMonitorIfaceIfaceStreams().
			Where(monitorifaceifacestream.InterfaceEQ(item.Interface)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.MonitorIfaceIfaceStream.Create().
				SetAccountID(account.ID).
				SetInterface(item.Interface).
				SetIPAddr(item.IpAddr).
				SetTotalUp(currTotalUp).             // 记录永久累计值
				SetTotalUpAPIValue(currTotalUp).     // 记录原始参考值
				SetTotalDown(currTotalDown).         // 记录永久累计值
				SetTotalDownAPIValue(currTotalDown). // 记录原始参考值
				Exec(ctx)
			if err != nil {
				return err
			}
			continue
		}

		// 计算增量
		var deltaTotalUp int64
		if currTotalUp < first.TotalUpAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalUp = currTotalUp
		} else {
			// 正常增量
			deltaTotalUp = currTotalUp - first.TotalUpAPIValue
		}

		var deltaTotalDown int64
		if currTotalDown < first.TotalDownAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalDown = currTotalDown
		} else {
			// 正常增量
			deltaTotalDown = currTotalDown - first.TotalDownAPIValue
		}

		newTotalUp := first.TotalUp + deltaTotalUp
		newTotalDown := first.TotalDown + deltaTotalDown

		// 更新
		err = global.GvaEntDb.MonitorIfaceIfaceStream.UpdateOne(first).
			SetIPAddr(item.IpAddr).
			SetTotalUp(newTotalUp).              // 更新永久累计值
			SetTotalUpAPIValue(currTotalUp).     // 更新原始参考值
			SetTotalDown(newTotalDown).          // 更新永久累计值
			SetTotalDownAPIValue(currTotalDown). // 更新原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	}

	return nil
}

// 监控中心 线路监控 IPv6线路详情
func RecordIpv6Stream(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// IPv6线路详情
	ipv6LineMonitoring, err := ikuaiClient.GetIPv6LineMonitoring(ctx)
	if err != nil {
		return err
	}
	for _, item := range ipv6LineMonitoring.Data {

		currTotalUpload := cast.ToInt64(item.TotalUpload)
		currTotalDownload := cast.ToInt64(item.TotalDownload)

		// 查询
		first, err := account.QueryIpv6Streams().
			Where(ipv6stream.InterfaceEQ(item.Interface)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.Ipv6Stream.Create().
				SetAccountID(account.ID).
				SetInterface(item.Interface).
				SetTotalUpload(currTotalUpload).             // 记录永久累计值
				SetTotalUploadAPIValue(currTotalUpload).     // 记录原始参考值
				SetTotalDownload(currTotalDownload).         // 记录永久累计值
				SetTotalDownloadAPIValue(currTotalDownload). // 记录原始参考值
				Exec(ctx)
			if err != nil {
				return err
			}
			continue
		}

		// 计算增量
		var deltaTotalUpload int64
		if currTotalUpload < first.TotalUploadAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalUpload = currTotalUpload
		} else {
			// 正常增量
			deltaTotalUpload = currTotalUpload - first.TotalUploadAPIValue
		}

		var deltaTotalDownload int64
		if currTotalDownload < first.TotalDownloadAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalDownload = currTotalDownload
		} else {
			// 正常增量
			deltaTotalDownload = currTotalDownload - first.TotalDownloadAPIValue
		}

		newTotalUpload := first.TotalUpload + deltaTotalUpload
		newTotalDownload := first.TotalDownload + deltaTotalDownload

		// 更新
		err = global.GvaEntDb.Ipv6Stream.UpdateOne(first).
			SetTotalUpload(newTotalUpload).              // 更新永久累计值
			SetTotalUploadAPIValue(currTotalUpload).     // 更新原始参考值
			SetTotalDownload(newTotalDownload).          // 更新永久累计值
			SetTotalDownloadAPIValue(currTotalDownload). // 更新原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	}

	return nil
}

// 监控中心 负载监控
func RecordMonitorSystem(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// 网络连接数 / 在线终端
	loadMonitoring, err := ikuaiClient.GetLoadMonitoring(ctx, "month")
	if err != nil {
		slog.ErrorContext(ctx, "获取 网络连接数 / 在线终端 失败",
			slog.Any("err", err),
		)
		return err
	}

	for _, item := range loadMonitoring.ConnNum {

		// 日期
		day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
		currConnNum := cast.ToInt64(item.ConnNum)

		// 写原始数据（核心）
		err := coreDb.MonitorMetricRaw.Create().
			SetTime(time.Now()).
			SetMetricType(monitormetricraw.MetricTypeMonitorSystemConnNum).
			SetSubType(monitormetricraw.SubTypeConnNum).
			SetIdentifier(gotime.SetCurrent(day).Format()).
			SetValue(currConnNum).
			Exec(ctx)
		if err != nil {
			return err
		}

		// 查询
		first, err := account.QueryMonitorSystemConnNums().
			Where(monitorsystemconnnum.DateEQ(day)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.MonitorSystemConnNum.Create().
				SetAccountID(account.ID).
				SetDate(day).
				SetConnNumAPIValue(currConnNum).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {
			// 更新
			if currConnNum != first.ConnNumAPIValue {
				err = global.GvaEntDb.MonitorSystemConnNum.UpdateOne(first).
					SetConnNumAPIValue(currConnNum).
					Exec(ctx)
				if err != nil {
					return err
				}
			}
		}
	}
	for _, item := range loadMonitoring.ConnNum {

		// 日期
		day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
		currConnNum := cast.ToInt64(item.ConnNum)

		// 查询前一天记录，计算增长
		prevDay := day.AddDate(0, 0, -1)
		var prevConnNum int64 = 0
		prev, err := account.QueryMonitorSystemConnNums().
			Where(monitorsystemconnnum.DateEQ(prevDay)).
			Select(
				monitorsystemconnnum.FieldConnNumAPIValue,
			).
			First(ctx)
		if err == nil {
			prevConnNum = prev.ConnNumAPIValue
		}
		dailyDeltaConnNum := currConnNum - prevConnNum

		// 查询记录
		first, err := account.QueryMonitorSystemConnNums().
			Where(monitorsystemconnnum.DateEQ(day)).
			First(ctx)
		if err == nil {
			// 更新记录
			if dailyDeltaConnNum != first.ConnNumDailyDelta {
				err = global.GvaEntDb.MonitorSystemConnNum.UpdateOne(first).
					SetConnNumDailyDelta(dailyDeltaConnNum).
					Exec(ctx)
				if err != nil {
					return err
				}
			}
		}
	}

	for _, item := range loadMonitoring.OnTerminal {

		// 日期
		day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
		currOnTerminal := cast.ToInt64(item.OnTerminal)

		// 写原始数据（核心）
		err := coreDb.MonitorMetricRaw.Create().
			SetTime(time.Now()).
			SetMetricType(monitormetricraw.MetricTypeMonitorSystemOnTerminal).
			SetSubType(monitormetricraw.SubTypeOnTerminal).
			SetIdentifier(gotime.SetCurrent(day).Format()).
			SetValue(currOnTerminal).
			Exec(ctx)
		if err != nil {
			return err
		}

		// 查询
		first, err := account.QueryMonitorSystemOnTerminals().
			Where(monitorsystemonterminal.DateEQ(day)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.MonitorSystemOnTerminal.Create().
				SetAccountID(account.ID).
				SetDate(day).
				SetOnTerminalAPIValue(currOnTerminal).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {
			// 更新
			if currOnTerminal != first.OnTerminalAPIValue {
				err = global.GvaEntDb.MonitorSystemOnTerminal.UpdateOne(first).
					SetOnTerminalAPIValue(currOnTerminal).
					Exec(ctx)
				if err != nil {
					return err
				}
			}
		}
	}
	for _, item := range loadMonitoring.OnTerminal {

		// 日期
		day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
		currOnTerminal := cast.ToInt64(item.OnTerminal)

		// 查询前一天记录，计算增长
		prevDay := day.AddDate(0, 0, -1)
		var prevOnTerminal int64 = 0
		prev, err := account.QueryMonitorSystemOnTerminals().
			Where(monitorsystemonterminal.DateEQ(prevDay)).
			Select(
				monitorsystemonterminal.FieldOnTerminalAPIValue,
			).
			First(ctx)
		if err == nil {
			prevOnTerminal = prev.OnTerminalAPIValue
		}
		dailyDeltaOnTerminal := currOnTerminal - prevOnTerminal

		// 查询记录
		first, err := account.QueryMonitorSystemOnTerminals().
			Where(monitorsystemonterminal.DateEQ(day)).
			First(ctx)
		if err == nil {
			// 更新记录
			if dailyDeltaOnTerminal != first.OnTerminalDailyDelta {
				err = global.GvaEntDb.MonitorSystemOnTerminal.UpdateOne(first).
					SetOnTerminalDailyDelta(dailyDeltaOnTerminal).
					Exec(ctx)
				if err != nil {
					return err
				}
			}
		}
	}

	// 总转发包数 / 网络负载
	loadMonitoringRateStat, err := ikuaiClient.GetLoadMonitoringRateStat(ctx, "month")
	if err != nil {
		slog.ErrorContext(ctx, "获取 总转发包数 / 网络负载 失败",
			slog.Any("err", err),
		)
		return err
	}
	for _, item := range loadMonitoringRateStat.RateStat {

		// 日期
		day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
		currMaxUpload := item.MaxUpload
		currMaxDownload := item.MaxDownload
		currRxPackages := item.RxPackages
		currTxPackages := item.TxPackages

		// 查询记录
		first, err := account.QueryMonitorSystemRateStats().
			Where(monitorsystemratestat.DateEQ(day)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建记录
			err = global.GvaEntDb.MonitorSystemRateStat.Create().
				SetAccountID(account.ID).
				SetDate(day).
				SetMaxUpload(currMaxUpload).
				SetMaxDownload(currMaxDownload).
				SetRxPackages(currRxPackages).
				SetTxPackages(currTxPackages).
				SetTotalPackages(currRxPackages + currTxPackages).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {
			// 更新记录
			if cmp.Compare(first.MaxUpload, currMaxUpload) == 0 &&
				cmp.Compare(first.MaxDownload, currMaxDownload) == 0 &&
				cmp.Compare(first.RxPackages, currRxPackages) == 0 &&
				cmp.Compare(first.TxPackages, currTxPackages) == 0 {
				continue
			}
			err = global.GvaEntDb.MonitorSystemRateStat.UpdateOne(first).
				SetMaxUpload(currMaxUpload).
				SetMaxDownload(currMaxDownload).
				SetRxPackages(currRxPackages).
				SetTxPackages(currTxPackages).
				SetTotalPackages(currRxPackages + currTxPackages).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}
	for _, item := range loadMonitoringRateStat.RateStat {

		// 日期
		day := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time
		currTotalPackages := item.RxPackages + item.TxPackages

		// 查询前一天记录，计算增长
		prevDay := day.AddDate(0, 0, -1)
		var prevTotalPackages int64 = 0
		prev, err := account.QueryMonitorSystemRateStats().
			Where(monitorsystemratestat.DateEQ(prevDay)).
			Select(
				monitorsystemratestat.FieldTotalPackages,
			).
			First(ctx)
		if err == nil {
			prevTotalPackages = prev.TotalPackages
		}
		dailyDeltaTotalPackages := currTotalPackages - prevTotalPackages

		// 查询记录
		first, err := account.QueryMonitorSystemRateStats().
			Where(monitorsystemratestat.DateEQ(day)).
			First(ctx)
		if err == nil {
			// 更新记录
			if cmp.Compare(first.TotalPackagesDailyDelta, dailyDeltaTotalPackages) == 0 {
				continue
			}
			err = global.GvaEntDb.MonitorSystemRateStat.UpdateOne(first).
				SetTotalPackagesDailyDelta(dailyDeltaTotalPackages).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// 监控中心 行为洞察 协议列表
func RecordIkuaiMonitorAppFlowProto3List(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	var buildSig = func(
		appname string, proto1Name string, proto2Name string,
		totalUp int64, totalUpAPIValue int64, totalDown int64, totalDownAPIValue int64, total int64, totalAPIValue int64,
	) string {
		var b strings.Builder
		b.Grow(128) // 预分配
		b.WriteString(appname)
		b.WriteByte('|')
		b.WriteString(proto1Name)
		b.WriteByte('|')
		b.WriteString(proto2Name)
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(totalUp, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(totalUpAPIValue, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(totalDown, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(totalDownAPIValue, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(total, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(totalAPIValue, 10))
		return b.String()
	}

	// 协议对照
	protocolMapping, err := ikuaiClient.GetProtocolMapping(ctx)
	if err != nil {
		return err
	}

	// 协议列表
	protocolList, err := ikuaiClient.GetProtocolList(ctx)
	if err != nil {
		return err
	}
	for _, item := range protocolList.Data {

		// 协议名称
		appname := protocolMapping[cast.ToString(item.AppID)]
		proto1Name := protocolMapping[item.Proto1Name]
		proto2Name := protocolMapping[item.Proto2Name]

		currTotalUp := cast.ToInt64(item.TotalUp)
		currTotalDown := cast.ToInt64(item.TotalDown)
		currTotal := currTotalUp + currTotalDown

		// 查询
		first, err := account.QueryMonitorAppFlowProto3Lists().
			Where(monitorappflowproto3list.AppidEQ(item.AppID)).
			Where(monitorappflowproto3list.Proto1IDEQ(item.Proto1Name)).
			Where(monitorappflowproto3list.Proto2IDEQ(item.Proto2Name)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.MonitorAppFlowProto3List.Create().
				SetAccountID(account.ID).
				SetAppid(item.AppID).
				SetAppname(appname).
				SetProto1ID(item.Proto1Name).
				SetProto1Name(proto1Name).
				SetProto2ID(item.Proto2Name).
				SetProto2Name(proto2Name).
				SetTotalUp(currTotalUp).             // 记录永久累计值
				SetTotalUpAPIValue(currTotalUp).     // 记录原始参考值
				SetTotalDown(currTotalDown).         // 记录永久累计值
				SetTotalDownAPIValue(currTotalDown). // 记录原始参考值
				SetTotal(currTotal).                 // 记录永久累计值
				SetTotalAPIValue(currTotal).         // 记录原始参考值
				Exec(ctx)
			if err != nil {
				return err
			}
			continue
		}

		// 计算增量
		var deltaTotalUp int64
		if currTotalUp < first.TotalUpAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalUp = currTotalUp
		} else {
			// 正常增量
			deltaTotalUp = currTotalUp - first.TotalUpAPIValue
		}

		var deltaTotalDown int64
		if currTotalDown < first.TotalDownAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotalDown = currTotalDown
		} else {
			// 正常增量
			deltaTotalDown = currTotalDown - first.TotalDownAPIValue
		}

		newTotalUp := first.TotalUp + deltaTotalUp
		newTotalDown := first.TotalDown + deltaTotalDown
		newTotal := newTotalUp + newTotalDown

		if cmp.Compare(
			buildSig(
				first.Appname,
				first.Proto1Name,
				first.Proto2Name,
				first.TotalUp,
				first.TotalUpAPIValue,
				first.TotalDown,
				first.TotalDownAPIValue,
				newTotal,
				first.TotalAPIValue,
			),
			buildSig(
				appname,
				proto1Name,
				proto2Name,
				newTotalUp,
				currTotalUp,
				newTotalDown,
				currTotalDown,
				newTotal,
				currTotal,
			),
		) == 0 {
			continue
		}

		// 更新
		err = global.GvaEntDb.MonitorAppFlowProto3List.UpdateOne(first).
			SetAppname(appname).
			SetProto1Name(proto1Name).
			SetProto2Name(proto2Name).
			SetTotalUp(newTotalUp).              // 更新永久累计值
			SetTotalUpAPIValue(currTotalUp).     // 更新原始参考值
			SetTotalDown(newTotalDown).          // 更新永久累计值
			SetTotalDownAPIValue(currTotalDown). // 更新原始参考值
			SetTotal(newTotal).                  // 更新永久累计值
			SetTotalAPIValue(currTotal).         // 更新原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	}

	return nil
}

// 网络配置 DNS服务
func RecordIkuaiDNSCache(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// DNS缓存状态
	dNSCache, err := ikuaiClient.GetDNSCache(ctx)
	if err != nil {
		return err
	}
	for _, item := range dNSCache.Data {

		// 日期
		day := cast.ToString(item.Date)

		if day == "" || day == "0" {
			// 需要记录到 DnsDnsCacheTotal

			currHit := item.Hit
			currMiss := item.Miss
			currRequest := item.Request

			// 查询
			first, err := account.QueryDNSDNSCacheTotals().
				First(ctx)
			if err != nil {
				if !ent.IsNotFound(err) {
					return err
				}
				// 创建
				err = global.GvaEntDb.DnsDnsCacheTotal.Create().
					SetAccountID(account.ID).
					SetHit(currHit).
					SetHitAPIValue(currHit).
					SetMiss(currMiss).
					SetMissAPIValue(currMiss).
					SetRequest(currRequest).
					SetRequestAPIValue(currRequest).
					Exec(ctx)
				if err != nil {
					return err
				}
			} else {

				// 计算增量
				deltaHit := int64(0)
				if currHit < first.HitAPIValue {
					// 检测到重置（重启/内存回收/跨天）
					deltaHit = currHit
				} else {
					// 正常增量
					deltaHit = currHit - first.HitAPIValue
				}
				newHit := first.Hit + deltaHit

				deltaMiss := int64(0)
				if currMiss < first.MissAPIValue {
					// 检测到重置（重启/内存回收/跨天）
					deltaMiss = currMiss
				} else {
					// 正常增量
					deltaMiss = currMiss - first.MissAPIValue
				}
				newMiss := first.Miss + deltaMiss

				deltaRequest := int64(0)
				if currRequest < first.RequestAPIValue {
					// 检测到重置（重启/内存回收/跨天）
					deltaRequest = currRequest
				} else {
					// 正常增量
					deltaRequest = currRequest - first.RequestAPIValue
				}
				newRequest := first.Request + deltaRequest

				// 更新
				if cmp.Compare(first.Hit, newHit) == 0 &&
					cmp.Compare(first.HitAPIValue, currHit) == 0 &&
					cmp.Compare(first.Miss, newMiss) == 0 &&
					cmp.Compare(first.MissAPIValue, currMiss) == 0 &&
					cmp.Compare(first.Request, newRequest) == 0 &&
					cmp.Compare(first.RequestAPIValue, currRequest) == 0 {
					continue
				}
				err = global.GvaEntDb.DnsDnsCacheTotal.UpdateOne(first).
					SetHit(newHit).
					SetHitAPIValue(currHit).
					SetMiss(newMiss).
					SetMissAPIValue(currMiss).
					SetRequest(newRequest).
					SetRequestAPIValue(currRequest).
					Exec(ctx)
				if err != nil {
					return err
				}
			}

		} else {
			// 其他的记录到 DnsDnsCache

			dateTime := gotime.SetCurrentParse(day).Time
			currHit := item.Hit
			currMiss := item.Miss
			currRequest := item.Request

			// 查询
			first, err := account.QueryDNSDNSCaches().
				Where(dnsdnscache.DateEQ(dateTime)).
				First(ctx)
			if err != nil {
				if !ent.IsNotFound(err) {
					return err
				}
				// 创建
				err = global.GvaEntDb.DnsDnsCache.Create().
					SetAccountID(account.ID).
					SetDate(dateTime).
					SetHit(currHit).
					SetHitAPIValue(currHit).
					SetMiss(currMiss).
					SetMissAPIValue(currMiss).
					SetRequest(currRequest).
					SetRequestAPIValue(currRequest).
					Exec(ctx)
				if err != nil {
					return err
				}
			} else {

				// 计算增量
				deltaHit := int64(0)
				if currHit < first.HitAPIValue {
					// 检测到重置（重启/内存回收/跨天）
					deltaHit = currHit
				} else {
					// 正常增量
					deltaHit = currHit - first.HitAPIValue
				}
				newHit := first.Hit + deltaHit

				deltaMiss := int64(0)
				if currMiss < first.MissAPIValue {
					// 检测到重置（重启/内存回收/跨天）
					deltaMiss = currMiss
				} else {
					// 正常增量
					deltaMiss = currMiss - first.MissAPIValue
				}
				newMiss := first.Miss + deltaMiss

				deltaRequest := int64(0)
				if currRequest < first.RequestAPIValue {
					// 检测到重置（重启/内存回收/跨天）
					deltaRequest = currRequest
				} else {
					// 正常增量
					deltaRequest = currRequest - first.RequestAPIValue
				}
				newRequest := first.Request + deltaRequest

				// 更新
				if cmp.Compare(first.Hit, newHit) == 0 &&
					cmp.Compare(first.HitAPIValue, currHit) == 0 &&
					cmp.Compare(first.Miss, newMiss) == 0 &&
					cmp.Compare(first.MissAPIValue, currMiss) == 0 &&
					cmp.Compare(first.Request, newRequest) == 0 &&
					cmp.Compare(first.RequestAPIValue, currRequest) == 0 {
					continue
				}
				err = global.GvaEntDb.DnsDnsCache.UpdateOne(first).
					SetHit(newHit).
					SetHitAPIValue(currHit).
					SetMiss(newMiss).
					SetMissAPIValue(currMiss).
					SetRequest(newRequest).
					SetRequestAPIValue(currRequest).
					Exec(ctx)
				if err != nil {
					return err
				}
			}

		}

	}
	for _, item := range dNSCache.Data {

		date := cast.ToString(item.Date)
		if date == "" || date == "0" {
			continue
		}

		// 日期
		day := gotime.SetCurrentParse(date).Time
		currHit := item.Hit
		currMiss := item.Miss
		currRequest := item.Request

		// 查询前一天记录，计算增长
		prevDay := day.AddDate(0, 0, -1)
		var prevHit int64 = 0
		var prevMiss int64 = 0
		var prevRequest int64 = 0
		prev, err := account.QueryDNSDNSCaches().
			Where(dnsdnscache.DateEQ(prevDay)).
			Select(
				dnsdnscache.FieldHit,
				dnsdnscache.FieldMiss,
				dnsdnscache.FieldRequest,
			).
			First(ctx)
		if err == nil {
			prevHit = prev.Hit
			prevMiss = prev.Miss
			prevRequest = prev.Request
		}
		dailyDeltaHit := currHit - prevHit
		dailyDeltaMiss := currMiss - prevMiss
		dailyDeltaRequest := currRequest - prevRequest

		// 查询记录
		first, err := account.QueryDNSDNSCaches().
			Where(dnsdnscache.DateEQ(day)).
			First(ctx)
		if err == nil {

			// 更新记录
			if cmp.Compare(first.HitDailyDelta, dailyDeltaHit) == 0 &&
				cmp.Compare(first.HitAPIValue, currHit) == 0 &&
				cmp.Compare(first.MissDailyDelta, dailyDeltaMiss) == 0 &&
				cmp.Compare(first.MissAPIValue, currMiss) == 0 &&
				cmp.Compare(first.RequestDailyDelta, dailyDeltaRequest) == 0 &&
				cmp.Compare(first.RequestAPIValue, currRequest) == 0 {
				continue
			}
			err = global.GvaEntDb.DnsDnsCache.UpdateOne(first).
				SetHitDailyDelta(dailyDeltaHit).
				SetMissDailyDelta(dailyDeltaMiss).
				SetRequestDailyDelta(dailyDeltaRequest).
				Exec(ctx)
			if err != nil {
				return err
			}
		}

	}

	return nil
}

// 监控中心 终端监控
func RecordIkuaiMonitorLanip(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// 监控中心 终端监控 IPv4
	terminalMonitoringIpv4, err := ikuaiClient.GetTerminalMonitoringIpv4(ctx)
	if err != nil {
		return err
	}
	for _, item := range terminalMonitoringIpv4.Data {

		currTtermname := item.Termname
		currIPAddr := item.IPAddr
		currIPVersion := monitorlanip.IPVersion4
		currMac := item.Mac
		currInterface := item.Interface
		currTotalUp := item.TotalUp
		currTotalDown := item.TotalDown
		currTodayTotal := item.TodayTotal
		currUptime := gotime.SetCurrentParse(item.Uptime).Time
		currClientType := item.ClientType
		currClientTypeID := item.ClientTypeID
		currClientVendor := item.ClientVendor
		currClientModel := types.UnescapeIfNeeded(item.ClientModel)

		// 查询记录
		first, err := account.QueryMonitorLanips().
			Where(monitorlanip.MACEQ(currMac)).
			Where(monitorlanip.IPVersionEQ(currIPVersion)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.MonitorLanip.Create().
				SetAccountID(account.ID).
				SetTermname(currTtermname).
				SetIPAddr(currIPAddr).
				SetIPVersion(currIPVersion).
				SetMAC(currMac).
				SetInterface(currInterface).
				SetTotalUp(currTotalUp).
				SetTotalUpAPIValue(currTotalUp).
				SetTotalDown(currTotalDown).
				SetTotalDownAPIValue(currTotalDown).
				SetTodayTotal(currTodayTotal).
				SetTodayTotalAPIValue(currTodayTotal).
				SetUptime(currUptime).
				SetClientType(currClientType).
				SetClientTypeid(currClientTypeID).
				SetClientVendor(currClientVendor).
				SetClientModel(currClientModel).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 计算增量
			deltaTotalUp := int64(0)
			if currTotalUp < first.TotalUpAPIValue {
				// 检测到重置（重启/内存回收/跨天）
				deltaTotalUp = currTotalUp
			} else {
				// 正常增量
				deltaTotalUp = currTotalUp - first.TotalUpAPIValue
			}
			newTotalUp := first.TotalUp + deltaTotalUp

			deltaTotalDown := int64(0)
			if currTotalDown < first.TotalDownAPIValue {
				// 检测到重置（重启/内存回收/跨天）
				deltaTotalDown = currTotalDown
			} else {
				// 正常增量
				deltaTotalDown = currTotalDown - first.TotalDownAPIValue
			}
			newTotalDown := first.TotalDown + deltaTotalDown

			deltaTodayTotal := int64(0)
			if currTodayTotal < first.TodayTotalAPIValue {
				// 检测到重置（重启/内存回收/跨天）
				deltaTodayTotal = currTodayTotal
			} else {
				// 正常增量
				deltaTodayTotal = currTodayTotal - first.TodayTotalAPIValue
			}
			newTodayTotal := first.TodayTotal + deltaTodayTotal

			// 更新
			if cmp.Compare(first.Termname, currTtermname) == 0 &&
				cmp.Compare(first.IPAddr, currIPAddr) == 0 &&
				cmp.Compare(first.TotalUp, newTotalUp) == 0 &&
				cmp.Compare(first.TotalUpAPIValue, currTotalUp) == 0 &&
				cmp.Compare(first.TotalDown, newTotalDown) == 0 &&
				cmp.Compare(first.TotalDownAPIValue, currTotalDown) == 0 &&
				cmp.Compare(first.TodayTotal, newTodayTotal) == 0 &&
				cmp.Compare(first.TodayTotalAPIValue, currTodayTotal) == 0 &&
				first.Uptime.Equal(currUptime) &&
				cmp.Compare(first.ClientType, currClientType) == 0 &&
				cmp.Compare(first.ClientTypeid, currClientTypeID) == 0 &&
				cmp.Compare(first.ClientVendor, currClientVendor) == 0 &&
				cmp.Compare(first.ClientModel, currClientModel) == 0 {
				continue
			}
			err = global.GvaEntDb.MonitorLanip.UpdateOne(first).
				SetTermname(currTtermname).
				SetIPAddr(currIPAddr).
				SetInterface(currInterface).
				SetTotalUp(newTotalUp).
				SetTotalUpAPIValue(currTotalUp).
				SetTotalDown(newTotalDown).
				SetTotalDownAPIValue(currTotalDown).
				SetTodayTotal(newTodayTotal).
				SetTodayTotalAPIValue(currTodayTotal).
				SetUptime(currUptime).
				SetClientType(currClientType).
				SetClientTypeid(currClientTypeID).
				SetClientVendor(currClientVendor).
				SetClientModel(currClientModel).
				Exec(ctx)
			if err != nil {
				return err
			}
		}

	}

	// 监控中心 终端监控 IPv6
	terminalMonitoringIpv6, err := ikuaiClient.GetTerminalMonitoringIPv6(ctx)
	if err != nil {
		return err
	}
	for _, item := range terminalMonitoringIpv6.Data {

		currTtermname := item.Termname
		currIPAddr := item.IPAddr
		currIPVersion := monitorlanip.IPVersion6
		currMac := item.Mac
		currInterface := item.Interface
		currTotalUp := item.TotalUp
		currTotalDown := item.TotalDown
		currTodayTotal := item.TodayTotal
		currUptime := gotime.SetCurrentParse(item.Uptime).Time
		currClientType := item.ClientType
		currClientTypeID := item.ClientTypeID
		currClientVendor := item.ClientVendor
		currClientModel := types.UnescapeIfNeeded(item.ClientModel)

		// 查询记录
		first, err := account.QueryMonitorLanips().
			Where(monitorlanip.MACEQ(currMac)).
			Where(monitorlanip.IPVersionEQ(currIPVersion)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.MonitorLanip.Create().
				SetAccountID(account.ID).
				SetTermname(currTtermname).
				SetIPAddr(currIPAddr).
				SetIPVersion(currIPVersion).
				SetMAC(currMac).
				SetInterface(currInterface).
				SetTotalUp(currTotalUp).
				SetTotalUpAPIValue(currTotalUp).
				SetTotalDown(currTotalDown).
				SetTotalDownAPIValue(currTotalDown).
				SetTodayTotal(currTodayTotal).
				SetTodayTotalAPIValue(currTodayTotal).
				SetUptime(currUptime).
				SetClientType(currClientType).
				SetClientTypeid(currClientTypeID).
				SetClientVendor(currClientVendor).
				SetClientModel(currClientModel).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 计算增量
			deltaTotalUp := int64(0)
			if currTotalUp < first.TotalUpAPIValue {
				// 检测到重置（重启/内存回收/跨天）
				deltaTotalUp = currTotalUp
			} else {
				// 正常增量
				deltaTotalUp = currTotalUp - first.TotalUpAPIValue
			}
			newTotalUp := first.TotalUp + deltaTotalUp

			deltaTotalDown := int64(0)
			if currTotalDown < first.TotalDownAPIValue {
				// 检测到重置（重启/内存回收/跨天）
				deltaTotalDown = currTotalDown
			} else {
				// 正常增量
				deltaTotalDown = currTotalDown - first.TotalDownAPIValue
			}
			newTotalDown := first.TotalDown + deltaTotalDown

			deltaTodayTotal := int64(0)
			if currTodayTotal < first.TodayTotalAPIValue {
				// 检测到重置（重启/内存回收/跨天）
				deltaTodayTotal = currTodayTotal
			} else {
				// 正常增量
				deltaTodayTotal = currTodayTotal - first.TodayTotalAPIValue
			}
			newTodayTotal := first.TodayTotal + deltaTodayTotal

			// 更新
			if cmp.Compare(first.Termname, currTtermname) == 0 &&
				cmp.Compare(first.IPAddr, currIPAddr) == 0 &&
				cmp.Compare(first.TotalUp, newTotalUp) == 0 &&
				cmp.Compare(first.TotalUpAPIValue, currTotalUp) == 0 &&
				cmp.Compare(first.TotalDown, newTotalDown) == 0 &&
				cmp.Compare(first.TotalDownAPIValue, currTotalDown) == 0 &&
				cmp.Compare(first.TodayTotal, newTodayTotal) == 0 &&
				cmp.Compare(first.TodayTotalAPIValue, currTodayTotal) == 0 &&
				first.Uptime.Equal(currUptime) &&
				cmp.Compare(first.ClientType, currClientType) == 0 &&
				cmp.Compare(first.ClientTypeid, currClientTypeID) == 0 &&
				cmp.Compare(first.ClientVendor, currClientVendor) == 0 &&
				cmp.Compare(first.ClientModel, currClientModel) == 0 {
				continue
			}
			err = global.GvaEntDb.MonitorLanip.UpdateOne(first).
				SetTermname(currTtermname).
				SetIPAddr(currIPAddr).
				SetInterface(currInterface).
				SetTotalUp(newTotalUp).
				SetTotalUpAPIValue(currTotalUp).
				SetTotalDown(newTotalDown).
				SetTotalDownAPIValue(currTotalDown).
				SetTodayTotal(newTodayTotal).
				SetTodayTotalAPIValue(currTodayTotal).
				SetUptime(currUptime).
				SetClientType(currClientType).
				SetClientTypeid(currClientTypeID).
				SetClientVendor(currClientVendor).
				SetClientModel(currClientModel).
				Exec(ctx)
			if err != nil {
				return err
			}
		}

	}

	return nil
}
