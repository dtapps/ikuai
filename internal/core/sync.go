package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/interfacetrafficstat"
	"ikuai/internal/ent/ipv6trafficstat"
	"ikuai/internal/ent/monitorappflowproto3list"
	"ikuai/internal/ent/monitorsystemconnnum"
	"ikuai/internal/ent/monitorsystemonterminal"
	"ikuai/internal/ent/waninterface"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"
	"log/slog"

	"github.com/spf13/cast"
	"go.dtapp.net/library/utils/gotime"
	"golang.org/x/sync/errgroup"
)

func StartSync(ctx context.Context) (err error) {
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
			ikuaiClient, err := ikuai.NewIKuaiClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				return err
			}

			// 登录
			err = ikuaiClient.Login(egCtx)
			if err != nil {
				return err
			}

			// 记录WAN接口
			err = RecordWanInterface(egCtx, account, ikuaiClient)
			if err != nil {
				return err
			}

			// 线路监控 线路监控
			err = RecordInterfaceTrafficStats(egCtx, account, ikuaiClient)
			if err != nil {
				return err
			}

			// 线路监控 IPv6线路详情
			err = RecordIpv6TrafficStat(egCtx, account, ikuaiClient)
			if err != nil {
				return err
			}

			// 监控中心 负载监控
			err = RecordMonitorSystem(egCtx, account, ikuaiClient)
			if err != nil {
				return err
			}

			// 监控中心 行为洞察 协议列表
			err = RecordMonitorAppFlowProto3List(egCtx, account, ikuaiClient)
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

// 记录WAN接口
func RecordWanInterface(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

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

		// 查询WAN接口
		wanInterface, err := account.QueryWanInterfaces().
			Where(waninterface.InterfaceEQ(wanInfo.WanStat.Interface)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建WAN接口
			err = global.GvaEntDb.WanInterface.Create().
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
				SetRtt(cast.ToFloat64(wanInfo.WanStat.Rtt)).
				SetTotal(wanInfo.WanStat.Total).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 处理 Total 累计值
			persistedTotal := wanInterface.Total
			currentTotal := wanInfo.WanStat.Total

			var newTotal int64

			if currentTotal < persistedTotal {
				newTotal = persistedTotal + currentTotal
				slog.DebugContext(ctx, "检测到重启，保留 Total 累计",
					slog.String("interface", wanInfo.WanStat.Interface),
					slog.Int64("persistedTotal", persistedTotal),
					slog.Int64("currentTotal", currentTotal),
					slog.Int64("newTotal", newTotal),
				)
			} else {
				newTotal = currentTotal
			}

			// 更新WAN接口
			err = global.GvaEntDb.WanInterface.UpdateOne(wanInterface).
				SetParentInterface(wanInfo.WanStat.ParentInterface).
				SetIPAddr(wanInfo.WanStat.IpAddr).
				SetGateway(wanInfo.WanStat.Gateway).
				SetInternet(wanInfo.WanStat.Internet).
				SetAutoSwitch(wanInfo.WanStat.AutoSwitch).
				SetResult(wanInfo.WanStat.Result).
				SetErrmsg(wanInfo.WanStat.Errmsg).
				SetComment(wanInfo.WanStat.Comment).
				SetIsp(wanInfo.WanStat.Isp).
				SetRtt(cast.ToFloat64(wanInfo.WanStat.Rtt)).
				SetTotal(newTotal).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// 线路监控 线路监控
func RecordInterfaceTrafficStats(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// 线路监控 线路监控
	lineMonitoring, err := ikuaiClient.GetLineMonitoring(ctx)
	if err != nil {
		return err
	}
	for _, item := range lineMonitoring.IfaceStream {

		// 查询
		interfaceTrafficStats, err := account.QueryInterfaceTrafficStats().
			Where(interfacetrafficstat.InterfaceEQ(item.Interface)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.InterfaceTrafficStat.Create().
				SetAccountID(account.ID).
				SetInterface(item.Interface).
				SetIPAddr(item.IpAddr).
				SetConnectNum(cast.ToInt(item.ConnectNum)).
				SetTotalUp(cast.ToInt64(item.TotalUp)).
				SetTotalDown(cast.ToInt64(item.TotalDown)).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 处理累计
			persistedTotalUp := interfaceTrafficStats.TotalUp
			currentTotalUp := cast.ToInt64(item.TotalUp)
			var newTotalUp int64

			if currentTotalUp < persistedTotalUp {
				newTotalUp = persistedTotalUp + currentTotalUp
				slog.DebugContext(ctx, "检测到重启，保留 TotalUp 累计",
					slog.String("interface", item.Interface),
					slog.Int64("persistedTotalUp", persistedTotalUp),
					slog.Int64("currentTotalUp", currentTotalUp),
					slog.Int64("newTotalUp", newTotalUp),
				)
			} else {
				newTotalUp = currentTotalUp
			}

			persistedTotalDown := interfaceTrafficStats.TotalDown
			currentTotalDown := cast.ToInt64(item.TotalDown)
			var newTotalDown int64

			if currentTotalDown < persistedTotalDown {
				newTotalDown = persistedTotalDown + currentTotalDown
				slog.DebugContext(ctx, "检测到重启，保留 TotalDown 累计",
					slog.String("interface", item.Interface),
					slog.Int64("persistedTotalDown", persistedTotalDown),
					slog.Int64("currentTotalDown", currentTotalDown),
					slog.Int64("newTotalDown", newTotalDown),
				)
			} else {
				newTotalDown = currentTotalDown
			}

			// 更新
			err = global.GvaEntDb.InterfaceTrafficStat.UpdateOne(interfaceTrafficStats).
				SetIPAddr(item.IpAddr).
				SetConnectNum(cast.ToInt(item.ConnectNum)).
				SetTotalUp(newTotalUp).
				SetTotalDown(newTotalDown).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// 线路监控 IPv6线路详情
func RecordIpv6TrafficStat(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// 线路监控 IPv6线路详情
	ipv6LineMonitoring, err := ikuaiClient.GetIPv6LineMonitoring(ctx)
	if err != nil {
		return err
	}
	for _, item := range ipv6LineMonitoring.Data {

		conn := cast.ToInt(item.Conn)

		// 查询
		ipv6TrafficStats, err := account.QueryIpv6TrafficStats().
			Where(ipv6trafficstat.InterfaceEQ(item.Interface)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.Ipv6TrafficStat.Create().
				SetAccountID(account.ID).
				SetInterface(item.Interface).
				SetConn(conn).
				SetTotalUpload(cast.ToInt64(item.TotalUpload)).
				SetTotalDownload(cast.ToInt64(item.TotalDownload)).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 处理累计
			persistedTotalUpload := ipv6TrafficStats.TotalUpload
			currentTotalUpload := cast.ToInt64(item.TotalUpload)
			var newTotalUpload int64

			if currentTotalUpload < persistedTotalUpload {
				newTotalUpload = persistedTotalUpload + currentTotalUpload
				slog.DebugContext(ctx, "检测到重启，保留 TotalUpload 累计",
					slog.String("interface", item.Interface),
					slog.Int64("persistedTotalUpload", persistedTotalUpload),
					slog.Int64("currentTotalUpload", currentTotalUpload),
					slog.Int64("newTotalUpload", newTotalUpload),
				)
			} else {
				newTotalUpload = currentTotalUpload
			}

			persistedTotalDownload := ipv6TrafficStats.TotalDownload
			currentTotalDownload := cast.ToInt64(item.TotalDownload)
			var newTotalDownload int64

			if currentTotalDownload < persistedTotalDownload {
				newTotalDownload = persistedTotalDownload + currentTotalDownload
				slog.DebugContext(ctx, "检测到重启，保留 TotalDownload 累计",
					slog.String("interface", item.Interface),
					slog.Int64("persistedTotalDownload", persistedTotalDownload),
					slog.Int64("currentTotalDownload", currentTotalDownload),
					slog.Int64("newTotalDownload", newTotalDownload),
				)
			} else {
				newTotalDownload = currentTotalDownload
			}

			// 判断是否需要更新
			if newTotalUpload != ipv6TrafficStats.TotalUpload || newTotalDownload != ipv6TrafficStats.TotalDownload || conn != ipv6TrafficStats.Conn {

				// 更新
				err = global.GvaEntDb.Ipv6TrafficStat.UpdateOne(ipv6TrafficStats).
					SetConn(conn).
					SetTotalUpload(newTotalUpload).
					SetTotalDownload(newTotalDownload).
					Exec(ctx)
				if err != nil {
					return err
				}

			}
		}
	}

	return nil
}

// 监控中心 负载监控
func RecordMonitorSystem(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	loadMonitoring, err := ikuaiClient.GetLoadMonitoring(ctx, "month")
	if err != nil {
		return err
	}

	for _, item := range loadMonitoring.ConnNum {

		syncAt := gotime.SetCurrentUnix(item.Timestamp).Time

		// 查询
		_, err := account.QueryMonitorSystemConnNums().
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
		}
	}

	for _, item := range loadMonitoring.OnTerminal {

		syncAt := gotime.SetCurrentUnix(item.Timestamp).Time

		// 查询
		_, err := account.QueryMonitorSystemOnTerminals().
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
		}
	}

	return nil
}

// 监控中心 行为洞察 协议列表
func RecordMonitorAppFlowProto3List(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// 行为洞察 协议列表
	protocolList, err := ikuaiClient.GetProtocolList(ctx)
	if err != nil {
		return err
	}
	for _, item := range protocolList.Data {

		// 查询
		first, err := account.QueryMonitorAppFlowProto3Lists().
			Where(monitorappflowproto3list.AppidEQ(item.AppID)).
			Where(monitorappflowproto3list.Proto1NameEQ(item.Proto1Name)).
			Where(monitorappflowproto3list.Proto2NameEQ(item.Proto2Name)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建
			err = global.GvaEntDb.MonitorAppFlowProto3List.Create().
				SetAccountID(account.ID).
				SetAppid(item.AppID).
				SetProto1Name(item.Proto1Name).
				SetProto2Name(item.Proto2Name).
				SetConnCnt(item.ConnCnt).
				SetTotalUp(item.TotalUp).
				SetTotalDown(item.TotalDown).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 处理累计
			persistedTotalUp := first.TotalUp
			currentTotalUp := cast.ToInt64(item.TotalUp)
			var newTotalUp int64

			if currentTotalUp < persistedTotalUp {
				newTotalUp = persistedTotalUp + currentTotalUp
				slog.DebugContext(ctx, "检测到重启，保留 TotalUp 累计",
					slog.Int64("AppID", item.AppID),
					slog.String("Proto1Name", item.Proto1Name),
					slog.String("Proto2Name", item.Proto2Name),
					slog.Int64("persistedTotalUp", persistedTotalUp),
					slog.Int64("currentTotalUp", currentTotalUp),
					slog.Int64("newTotalUp", newTotalUp),
				)
			} else {
				newTotalUp = currentTotalUp
			}

			persistedTotalDown := first.TotalDown
			currentTotalDown := cast.ToInt64(item.TotalDown)
			var newTotalDown int64

			if currentTotalDown < persistedTotalDown {
				newTotalDown = persistedTotalDown + currentTotalDown
				slog.DebugContext(ctx, "检测到重启，保留 TotalDown 累计",
					slog.Int64("AppID", item.AppID),
					slog.String("Proto1Name", item.Proto1Name),
					slog.String("Proto2Name", item.Proto2Name),
					slog.Int64("persistedTotalDown", persistedTotalDown),
					slog.Int64("currentTotalDown", currentTotalDown),
					slog.Int64("newTotalDown", newTotalDown),
				)
			} else {
				newTotalDown = currentTotalDown
			}

			// 判断是否需要更新
			if newTotalUp != first.TotalUp || newTotalDown != first.TotalDown || item.ConnCnt != first.ConnCnt {

				// 更新
				err = global.GvaEntDb.MonitorAppFlowProto3List.UpdateOne(first).
					SetConnCnt(item.ConnCnt).
					SetTotalUp(newTotalUp).
					SetTotalDown(newTotalDown).
					Exec(ctx)
				if err != nil {
					return err
				}

			}
		}
	}

	return nil
}
