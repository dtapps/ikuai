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
	"ikuai/internal/ent/monitorsystemconnnum"
	"ikuai/internal/ent/monitorsystemonterminal"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"
	"log/slog"
	"strconv"
	"strings"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
	"golang.org/x/sync/errgroup"
)

func StartSyncOr15Minute(ctx context.Context) (err error) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.Account.Query().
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
				return err
			}

			// 监控中心 线路监控 线路监控
			err = RecordMonitorIfaceIfaceStream(egCtx, account, ikuaiClient)
			if err != nil {
				return err
			}

			// 监控中心 线路监控 IPv6线路详情
			err = RecordIpv6Stream(egCtx, account, ikuaiClient)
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

func StartSyncOr5Minute(ctx context.Context) (err error) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.Account.Query().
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
			err = RecordMonitorAppFlowProto3List(egCtx, account, ikuaiClient)
			if err != nil {
				return err
			}

			// 网络配置 DNS服务
			err = RecordDNSCache(egCtx, account, ikuaiClient)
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

func StartSyncOr1Hour(ctx context.Context) (err error) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.Account.Query().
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

			// 监控中心 负载监控
			err = RecordMonitorSystem(egCtx, account, ikuaiClient)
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

func StartSyncOr5MinuteDetection(ctx context.Context) (err error) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.Account.Query().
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
				return err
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

	if err = eg.Wait(); err != nil {
		return err
	}

	return nil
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
		currRawTotal := wanInfo.WanStat.Total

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
				SetTotal(currRawTotal).        // 记录永久累计值
				SetLastRawTotal(currRawTotal). // 记录原始参考值
				Exec(ctx)
			if err != nil {
				return err
			}
			continue
		}

		// 计算增量
		var deltaTotal int64
		if currRawTotal < first.LastRawTotal {
			// 检测到重置（重启/内存回收/跨天）
			deltaTotal = currRawTotal
			slog.DebugContext(ctx,
				"检测到统计重置",
				slog.String("table", "HomepageWanStat"),
				slog.Int64("currRawTotal", currRawTotal),
				slog.Int64("LastRawTotal", first.LastRawTotal),
				slog.Int64("deltaTotal", deltaTotal),
			)
		} else {
			// 正常增量
			deltaTotal = currRawTotal - first.LastRawTotal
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
			SetTotal(newTotal).            // 更新永久累计值
			SetLastRawTotal(currRawTotal). // 更新原始参考值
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
		currRawConnectNum := cast.ToInt(item.ConnectNum)
		currRawUp := cast.ToInt64(item.TotalUp)
		currRawDown := cast.ToInt64(item.TotalDown)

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
				SetConnectNum(currRawConnectNum).
				SetTotalUp(currRawUp).       // 记录永久累计值
				SetLastRawUp(currRawUp).     // 记录原始参考值
				SetTotalDown(currRawDown).   // 记录永久累计值
				SetLastRawDown(currRawDown). // 记录原始参考值
				Exec(ctx)
			if err != nil {
				return err
			}
			continue
		}

		// 计算增量
		var deltaUp int64
		if currRawUp < first.LastRawUp {
			// 检测到重置（重启/内存回收/跨天）
			deltaUp = currRawUp
			slog.DebugContext(ctx,
				"检测到统计重置",
				slog.String("table", "MonitorIfaceIfaceStream"),
				slog.Int64("currRawUp", currRawUp),
				slog.Int64("LastRawUp", first.LastRawUp),
				slog.Int64("deltaUp", deltaUp),
			)
		} else {
			// 正常增量
			deltaUp = currRawUp - first.LastRawUp
		}

		var deltaDown int64
		if currRawDown < first.LastRawDown {
			// 检测到重置（重启/内存回收/跨天）
			deltaDown = currRawDown
			slog.DebugContext(ctx,
				"检测到统计重置",
				slog.String("table", "MonitorIfaceIfaceStream"),
				slog.Int64("currRawDown", currRawDown),
				slog.Int64("LastRawDown", first.LastRawDown),
				slog.Int64("deltaDown", deltaDown),
			)
		} else {
			// 正常增量
			deltaDown = currRawDown - first.LastRawDown
		}

		newTotalUp := first.TotalUp + deltaUp
		newTotalDown := first.TotalDown + deltaDown

		// 更新
		err = global.GvaEntDb.MonitorIfaceIfaceStream.UpdateOne(first).
			SetIPAddr(item.IpAddr).
			SetConnectNum(currRawConnectNum).
			SetTotalUp(newTotalUp).      // 更新永久累计值
			SetLastRawUp(currRawUp).     // 更新原始参考值
			SetTotalDown(newTotalDown).  // 更新永久累计值
			SetLastRawDown(currRawDown). // 更新原始参考值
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

		currConn := cast.ToInt(item.Conn)
		currRawUpload := cast.ToInt64(item.TotalUpload)
		currRawDownload := cast.ToInt64(item.TotalDownload)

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
				SetConn(currConn).
				SetTotalUpload(currRawUpload).       // 记录永久累计值
				SetLastRawUpload(currRawUpload).     // 记录原始参考值
				SetTotalDownload(currRawDownload).   // 记录永久累计值
				SetLastRawDownload(currRawDownload). // 记录原始参考值
				Exec(ctx)
			if err != nil {
				return err
			}
			continue
		}

		// 计算增量
		var deltaUpload int64
		if currRawUpload < first.LastRawUpload {
			// 检测到重置（重启/内存回收/跨天）
			deltaUpload = currRawUpload
			slog.DebugContext(ctx,
				"检测到统计重置",
				slog.String("table", "Ipv6Stream"),
				slog.Int64("currRawUpload", currRawUpload),
				slog.Int64("LastRawUpload", first.LastRawUpload),
				slog.Int64("deltaUpload", deltaUpload),
			)
		} else {
			// 正常增量
			deltaUpload = currRawUpload - first.LastRawUpload
		}

		var deltaDownload int64
		if currRawDownload < first.LastRawDownload {
			// 检测到重置（重启/内存回收/跨天）
			deltaDownload = currRawDownload
			slog.DebugContext(ctx,
				"检测到统计重置",
				slog.String("table", "Ipv6Stream"),
				slog.Int64("currRawDownload", currRawDownload),
				slog.Int64("LastRawDownload", first.LastRawDownload),
				slog.Int64("deltaDownload", deltaDownload),
			)
		} else {
			// 正常增量
			deltaDownload = currRawDownload - first.LastRawDownload
		}

		newTotalUpload := first.TotalUpload + deltaUpload
		newTotalDownload := first.TotalDownload + deltaDownload

		// 更新
		err = global.GvaEntDb.Ipv6Stream.UpdateOne(first).
			SetConn(currConn).
			SetTotalUpload(newTotalUpload).      // 更新永久累计值
			SetLastRawUpload(currRawUpload).     // 更新原始参考值
			SetTotalDownload(newTotalDownload).  // 更新永久累计值
			SetLastRawDownload(currRawDownload). // 更新原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	}

	return nil
}

// 监控中心 负载监控
func RecordMonitorSystem(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// 负载监控
	loadMonitoring, err := ikuaiClient.GetLoadMonitoring(ctx, "month")
	if err != nil {
		return err
	}

	for _, item := range loadMonitoring.ConnNum {

		syncAt := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time

		// 查询
		first, err := account.QueryMonitorSystemConnNums().
			Where(monitorsystemconnnum.SyncAtEQ(syncAt)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.MonitorSystemConnNum.Create().
				SetAccountID(account.ID).
				SetSyncAt(syncAt).
				SetConnNum(item.ConnNum).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {
			// 更新
			if cmp.Compare(first.ConnNum, item.ConnNum) == 0 {
				continue
			}
			err = global.GvaEntDb.MonitorSystemConnNum.UpdateOne(first).
				SetConnNum(item.ConnNum).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	for _, item := range loadMonitoring.OnTerminal {

		syncAt := gotime.SetCurrentUnix(item.Timestamp).StartOfDay().Time

		// 查询
		first, err := account.QueryMonitorSystemOnTerminals().
			Where(monitorsystemonterminal.SyncAtEQ(syncAt)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.MonitorSystemOnTerminal.Create().
				SetAccountID(account.ID).
				SetSyncAt(syncAt).
				SetOnTerminal(item.OnTerminal).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {
			// 更新
			if cmp.Compare(first.OnTerminal, item.OnTerminal) == 0 {
				continue
			}
			err = global.GvaEntDb.MonitorSystemOnTerminal.UpdateOne(first).
				SetOnTerminal(item.OnTerminal).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// 监控中心 行为洞察 协议列表
func RecordMonitorAppFlowProto3List(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	var buildSig = func(
		appname string, proto1Name string, proto2Name string,
		connCnt int64, totalUp int64, lastRawUp int64, totalDown int64, lastRawDown int64, total int64, lastRawTotal int64,
	) string {
		var b strings.Builder
		b.Grow(128) // 预分配
		b.WriteString(appname)
		b.WriteByte('|')
		b.WriteString(proto1Name)
		b.WriteByte('|')
		b.WriteString(proto2Name)
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(connCnt, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(totalUp, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(lastRawUp, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(totalDown, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(lastRawDown, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(total, 10))
		b.WriteByte('|')
		b.WriteString(strconv.FormatInt(lastRawTotal, 10))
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

		currRawUp := cast.ToInt64(item.TotalUp)
		currRawDown := cast.ToInt64(item.TotalDown)
		currRawTotal := currRawUp + currRawDown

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
				SetConnCnt(item.ConnCnt).
				SetTotalUp(currRawUp).         // 记录永久累计值
				SetLastRawUp(currRawUp).       // 记录原始参考值
				SetTotalDown(currRawDown).     // 记录永久累计值
				SetLastRawDown(currRawDown).   // 记录原始参考值
				SetTotal(currRawTotal).        // 记录永久累计值
				SetLastRawTotal(currRawTotal). // 记录原始参考值
				Exec(ctx)
			if err != nil {
				return err
			}
			continue
		}

		// 计算增量
		var deltaUp int64
		if currRawUp < first.LastRawUp {
			// 检测到重置（重启/内存回收/跨天）
			deltaUp = currRawUp
			slog.DebugContext(ctx,
				"检测到统计重置",
				slog.Int64("AppID", item.AppID),
				slog.String("Proto1Name", item.Proto1Name),
				slog.String("Proto2Name", item.Proto2Name),
				slog.String("table", "MonitorAppFlowProto3List"),
				slog.Int64("currRawUp", currRawUp),
				slog.Int64("LastRawUp", first.LastRawUp),
				slog.Int64("deltaUp", deltaUp),
			)
		} else {
			// 正常增量
			deltaUp = currRawUp - first.LastRawUp
		}

		var deltaDown int64
		if currRawDown < first.LastRawDown {
			// 检测到重置（重启/内存回收/跨天）
			deltaDown = currRawDown
			slog.DebugContext(ctx,
				"检测到统计重置",
				slog.Int64("AppID", item.AppID),
				slog.String("Proto1Name", item.Proto1Name),
				slog.String("Proto2Name", item.Proto2Name),
				slog.String("table", "MonitorAppFlowProto3List"),
				slog.Int64("currRawDown", currRawDown),
				slog.Int64("LastRawDown", first.LastRawDown),
				slog.Int64("deltaDown", deltaDown),
			)
		} else {
			// 正常增量
			deltaDown = currRawDown - first.LastRawDown
		}

		newTotalUp := first.TotalUp + deltaUp
		newTotalDown := first.TotalDown + deltaDown
		newTotal := newTotalUp + newTotalDown

		if cmp.Compare(
			buildSig(
				first.Appname,
				first.Proto1Name,
				first.Proto2Name,
				first.ConnCnt,
				first.TotalUp,
				first.LastRawUp,
				first.TotalDown,
				first.LastRawDown,
				newTotal,
				currRawTotal,
			),
			buildSig(
				appname,
				proto1Name,
				proto2Name,
				item.ConnCnt,
				newTotalUp,
				currRawUp,
				newTotalDown,
				currRawDown,
				newTotal,
				currRawTotal,
			),
		) == 0 {
			continue
		}

		// 更新
		err = global.GvaEntDb.MonitorAppFlowProto3List.UpdateOne(first).
			SetAppname(appname).
			SetProto1Name(proto1Name).
			SetProto2Name(proto2Name).
			SetConnCnt(item.ConnCnt).
			SetTotalUp(newTotalUp).        // 更新永久累计值
			SetLastRawUp(currRawUp).       // 更新原始参考值
			SetTotalDown(newTotalDown).    // 更新永久累计值
			SetLastRawDown(currRawDown).   // 更新原始参考值
			SetTotal(newTotal).            // 更新永久累计值
			SetLastRawTotal(currRawTotal). // 更新原始参考值
			Exec(ctx)
		if err != nil {
			return err
		}

	}

	return nil
}

// 网络配置 DNS服务
func RecordDNSCache(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// DNS缓存状态
	dNSCache, err := ikuaiClient.GetDNSCache(ctx)
	if err != nil {
		return err
	}
	for _, item := range dNSCache.Data {

		// 日期
		date := cast.ToString(item.Date)

		if date == "" || date == "0" {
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
					SetLastHit(currHit).
					SetMiss(currMiss).
					SetLastMiss(currMiss).
					SetRequest(currRequest).
					SetLastRequest(currRequest).
					Exec(ctx)
				if err != nil {
					return err
				}
			} else {

				// 计算增量
				deltaHit := int64(0)
				if currHit < first.LastHit {
					// 检测到重置（重启/内存回收/跨天）
					deltaHit = currHit
					slog.DebugContext(ctx,
						"检测到统计重置",
						slog.String("table", "RecordDNSCache"),
						slog.Int64("currHit", currHit),
						slog.Int64("deltaHit", deltaHit),
					)
				} else {
					// 正常增量
					deltaHit = currHit - first.LastHit
				}
				newHit := first.Hit + deltaHit

				deltaMiss := int64(0)
				if currMiss < first.LastMiss {
					// 检测到重置（重启/内存回收/跨天）
					deltaMiss = currMiss
					slog.DebugContext(ctx,
						"检测到统计重置",
						slog.String("table", "RecordDNSCache"),
						slog.Int64("currMiss", currMiss),
						slog.Int64("deltaMiss", deltaMiss),
					)
				} else {
					// 正常增量
					deltaMiss = currMiss - first.LastMiss
				}
				newMiss := first.Miss + deltaMiss

				deltaRequest := int64(0)
				if currRequest < first.LastRequest {
					// 检测到重置（重启/内存回收/跨天）
					deltaRequest = currRequest
					slog.DebugContext(ctx,
						"检测到统计重置",
						slog.String("table", "RecordDNSCache"),
						slog.Int64("currRequest", currRequest),
						slog.Int64("deltaRequest", deltaRequest),
					)
				} else {
					// 正常增量
					deltaRequest = currRequest - first.LastRequest
				}
				newRequest := first.Request + deltaRequest

				// 更新
				if cmp.Compare(first.Hit, newHit) == 0 &&
					cmp.Compare(first.LastHit, currHit) == 0 &&
					cmp.Compare(first.Miss, newMiss) == 0 &&
					cmp.Compare(first.LastMiss, currMiss) == 0 &&
					cmp.Compare(first.Request, newRequest) == 0 &&
					cmp.Compare(first.LastRequest, currRequest) == 0 {
					continue
				}
				err = global.GvaEntDb.DnsDnsCacheTotal.UpdateOne(first).
					SetHit(newHit).
					SetLastHit(currHit).
					SetMiss(newMiss).
					SetLastMiss(currMiss).
					SetRequest(newRequest).
					SetLastRequest(currRequest).
					Exec(ctx)
				if err != nil {
					return err
				}
			}

		} else {
			// 其他的记录到 DnsDnsCache

			dateTime := gotime.SetCurrentParse(date).Time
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
					SetLastHit(currHit).
					SetMiss(currMiss).
					SetLastMiss(currMiss).
					SetRequest(currRequest).
					SetLastRequest(currRequest).
					Exec(ctx)
				if err != nil {
					return err
				}
			} else {

				// 计算增量
				deltaHit := int64(0)
				if currHit < first.LastHit {
					// 检测到重置（重启/内存回收/跨天）
					deltaHit = currHit
					slog.DebugContext(ctx,
						"检测到统计重置",
						slog.String("table", "RecordDNSCache"),
						slog.Time("dateTime", dateTime),
						slog.Int64("currHit", currHit),
						slog.Int64("deltaHit", deltaHit),
					)
				} else {
					// 正常增量
					deltaHit = currHit - first.LastHit
				}
				newHit := first.Hit + deltaHit

				deltaMiss := int64(0)
				if currMiss < first.LastMiss {
					// 检测到重置（重启/内存回收/跨天）
					deltaMiss = currMiss
					slog.DebugContext(ctx,
						"检测到统计重置",
						slog.String("table", "RecordDNSCache"),
						slog.Time("dateTime", dateTime),
						slog.Int64("currMiss", currMiss),
						slog.Int64("deltaMiss", deltaMiss),
					)
				} else {
					// 正常增量
					deltaMiss = currMiss - first.LastMiss
				}
				newMiss := first.Miss + deltaMiss

				deltaRequest := int64(0)
				if currRequest < first.LastRequest {
					// 检测到重置（重启/内存回收/跨天）
					deltaRequest = currRequest
					slog.DebugContext(ctx,
						"检测到统计重置",
						slog.String("table", "RecordDNSCache"),
						slog.Time("dateTime", dateTime),
						slog.Int64("currRequest", currRequest),
						slog.Int64("deltaRequest", deltaRequest),
					)
				} else {
					// 正常增量
					deltaRequest = currRequest - first.LastRequest
				}
				newRequest := first.Request + deltaRequest

				// 更新
				if cmp.Compare(first.Hit, newHit) == 0 &&
					cmp.Compare(first.LastHit, currHit) == 0 &&
					cmp.Compare(first.Miss, newMiss) == 0 &&
					cmp.Compare(first.LastMiss, currMiss) == 0 &&
					cmp.Compare(first.Request, newRequest) == 0 &&
					cmp.Compare(first.LastRequest, currRequest) == 0 {
					continue
				}
				err = global.GvaEntDb.DnsDnsCache.UpdateOne(first).
					SetHit(newHit).
					SetLastHit(currHit).
					SetMiss(newMiss).
					SetLastMiss(currMiss).
					SetRequest(newRequest).
					SetLastRequest(currRequest).
					Exec(ctx)
				if err != nil {
					return err
				}
			}

		}

	}

	return nil
}
