package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaimonitorlanip"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"
	"log/slog"

	"golang.org/x/sync/errgroup"
)

func StartSyncIkuaiOr3Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.IkuaiAccount.Query().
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

			// 获取爱快客户端
			ikuaiClient, err := ikuai.GetOrCreateClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取爱快客户端失败",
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

			// 监控中心 终端监控
			err = RecordIkuaiMonitorLanip(egCtx, account, ikuaiClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取监控中心 终端监控失败",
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

func StartSyncIkuaiOr5Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.IkuaiAccount.Query().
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

			// 获取爱快客户端
			ikuaiClient, err := ikuai.GetOrCreateClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取爱快客户端失败",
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

			// 监控中心 行为洞察 协议列表
			err = RecordIkuaiMonitorAppFlowProto3List(egCtx, account, ikuaiClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取监控中心 行为洞察 协议列表失败",
					slog.Any("err", err),
				)
			}

			// 网络配置 DNS服务
			err = RecordIkuaiDNSCache(egCtx, account, ikuaiClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取网络配置 DNS服务失败",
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

func StartSyncIkuaiOr5MinuteDetection(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.IkuaiAccount.Query().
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

			// 获取爱快客户端
			ikuaiClient, err := ikuai.GetOrCreateClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取爱快客户端失败",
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

			// 网络配置 内外网设置 IPv6设置 内网设置
			ipv6LanData, err := ikuaiClient.GetIpv6LanDataAndLanTotal(egCtx)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取网络配置 内外网设置 IPv6设置 内网设置失败",
					slog.Any("err", err),
				)
			}

			for _, item := range ipv6LanData.LanData {

				coreLogger.DebugContext(ctx, "检测",
					slog.Int64("id", item.ID),
					slog.String("ipv6_addr", item.Ipv6Addr),
					slog.String("enabled", item.Enabled),
				)

				// 判断 ipv6_addr 是否为空
				if len(item.Ipv6Addr) == 0 {
					// 可能异常了

					// 判断是否已启用
					if item.Enabled == "yes" {
						coreLogger.DebugContext(ctx, "已启用, 尝试停用",
							slog.Int64("id", item.ID),
						)
						// 停用
						err = ikuaiClient.GetIpv6LanDataAndLanTotalDisabled(ctx, item.ID)
						if err != nil {
							coreLogger.ErrorContext(ctx, "停用失败",
								slog.Any("err", err),
							)
							return err
						}
					}

					coreLogger.DebugContext(ctx, "未启用, 尝试启用",
						slog.Int64("id", item.ID),
					)

					// 启用
					err = ikuaiClient.GetIpv6LanDataAndLanTotalEnabled(ctx, item.ID)
					if err != nil {
						coreLogger.ErrorContext(ctx, "启用失败",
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
		coreLogger.ErrorContext(ctx, "并发执行失败",
			slog.Any("err", err),
		)
		return
	}
}

func StartSyncIkuaiOr15Minute(ctx context.Context) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.IkuaiAccount.Query().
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

			// 获取爱快客户端
			ikuaiClient, err := ikuai.GetOrCreateClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取爱快客户端失败",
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

			// 系统概览 WAN信息
			err = RecordIkuaiHomepageWanStat(egCtx, account, ikuaiClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取系统概览 WAN信息失败",
					slog.Any("err", err),
				)
			}

			// 监控中心 线路监控 线路监控
			err = RecordIkuaiMonitorIfaceIfaceStream(egCtx, account, ikuaiClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取监控中心 线路监控 线路监控失败",
					slog.Any("err", err),
				)
			}

			// 监控中心 线路监控 IPv6线路详情
			err = RecordIkuaiIpv6Stream(egCtx, account, ikuaiClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取监控中心 线路监控 IPv6线路详情失败",
					slog.Any("err", err),
				)
			}

			// 监控中心 负载监控
			err = RecordIkuaiMonitorSystem(egCtx, account, ikuaiClient)
			if err != nil {
				coreLogger.ErrorContext(egCtx, "获取监控中心 负载监控失败",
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

// 系统概览 WAN信息
func RecordIkuaiHomepageWanStat(ctx context.Context, account *ent.IkuaiAccount, ikuaiClient *ikuai.IKuaiClient) error {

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

		err = SyncIkuaiHomepageWanStatItem(ctx, account, *wanInfo)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 WAN信息 失败",
				slog.Any("err", err),
			)
		}

	}

	return nil
}

// 监控中心 线路监控 线路监控
func RecordIkuaiMonitorIfaceIfaceStream(ctx context.Context, account *ent.IkuaiAccount, ikuaiClient *ikuai.IKuaiClient) error {

	// 线路监控
	lineMonitoring, err := ikuaiClient.GetLineMonitoring(ctx)
	if err != nil {
		return err
	}
	for _, item := range lineMonitoring.IfaceStream {
		err := SyncIkuaiMonitorIfaceIfaceStreamItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 线路监控 线路监控 失败",
				slog.Any("err", err),
			)
		}
	}

	return nil
}

// 监控中心 线路监控 IPv6线路详情
func RecordIkuaiIpv6Stream(ctx context.Context, account *ent.IkuaiAccount, ikuaiClient *ikuai.IKuaiClient) error {

	// IPv6线路详情
	ipv6LineMonitoring, err := ikuaiClient.GetIPv6LineMonitoring(ctx)
	if err != nil {
		return err
	}
	for _, item := range ipv6LineMonitoring.Data {
		err := SyncIkuaiIpv6StreamItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 IPv6线路详情 失败",
				slog.Any("err", err),
			)
		}
	}

	return nil
}

// 监控中心 负载监控
func RecordIkuaiMonitorSystem(ctx context.Context, account *ent.IkuaiAccount, ikuaiClient *ikuai.IKuaiClient) error {

	// 网络连接数 / 在线终端
	loadMonitoring, err := ikuaiClient.GetLoadMonitoring(ctx, "month")
	if err != nil {
		coreLogger.ErrorContext(ctx, "获取 网络连接数 / 在线终端 失败",
			slog.Any("err", err),
		)
		return err
	}

	for _, item := range loadMonitoring.ConnNum {
		err := SyncIkuaiMonitorSystemConnNumItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 网络连接数 失败",
				slog.Any("err", err),
			)
		}
		err = IncreasedIkuaiMonitorSystemConnNumItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "计算增长 网络连接数 失败",
				slog.Any("err", err),
			)
		}
	}

	for _, item := range loadMonitoring.OnTerminal {
		err := SyncIkuaiMonitorSystemOnTerminalItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 在线终端 失败",
				slog.Any("err", err),
			)
		}
		err = IncreasedIkuaiMonitorSystemOnTerminalItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "计算增长 在线终端 失败",
				slog.Any("err", err),
			)
		}
	}

	// 总转发包数 / 网络负载
	loadMonitoringRateStat, err := ikuaiClient.GetLoadMonitoringRateStat(ctx, "month")
	if err != nil {
		coreLogger.ErrorContext(ctx, "获取 总转发包数 / 网络负载 失败",
			slog.Any("err", err),
		)
		return err
	}
	for _, item := range loadMonitoringRateStat.RateStat {
		err := SyncIkuaiMonitorSystemRateStatItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 总转发包数 / 网络负载 失败",
				slog.Any("err", err),
			)
		}
		err = IncreasedIkuaiMonitorSystemRateStatItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "计算增长 总转发包数 / 网络负载 失败",
				slog.Any("err", err),
			)
		}
	}

	return nil
}

// 监控中心 行为洞察 协议列表
func RecordIkuaiMonitorAppFlowProto3List(ctx context.Context, account *ent.IkuaiAccount, ikuaiClient *ikuai.IKuaiClient) error {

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
		err := SyncIkuaiMonitorAppFlowProto3ListItem(ctx, account, item, protocolMapping)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 协议列表 失败",
				slog.Any("err", err),
			)
		}
	}

	return nil
}

// 网络配置 DNS服务
func RecordIkuaiDNSCache(ctx context.Context, account *ent.IkuaiAccount, ikuaiClient *ikuai.IKuaiClient) error {

	// DNS缓存状态
	dNSCache, err := ikuaiClient.GetDNSCache(ctx)
	if err != nil {
		return err
	}
	for _, item := range dNSCache.Data {
		err := SyncIkuaiDnsDnsCacheItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 DNS缓存 失败",
				slog.Any("err", err),
			)
		}
		err = IncreasedIkuaiDnsDnsCacheItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "计算增长 DNS缓存 失败",
				slog.Any("err", err),
			)
		}
		err = SyncIkuaiDnsDnsCacheTotalItem(ctx, account, item)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 DNS缓存 总状态 失败",
				slog.Any("err", err),
			)
		}
	}

	return nil
}

// 监控中心 终端监控
func RecordIkuaiMonitorLanip(ctx context.Context, account *ent.IkuaiAccount, ikuaiClient *ikuai.IKuaiClient) error {

	// 监控中心 终端监控 IPv4
	terminalMonitoringIpv4, err := ikuaiClient.GetTerminalMonitoringIpv4(ctx)
	if err != nil {
		return err
	}
	for _, item := range terminalMonitoringIpv4.Data {
		err := SyncIkuaiMonitorLanipItem(ctx, account, item, ikuaimonitorlanip.IPVersion4)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 终端监控 IPv4 失败",
				slog.Any("err", err),
			)
		}
	}

	// 监控中心 终端监控 IPv6
	terminalMonitoringIpv6, err := ikuaiClient.GetTerminalMonitoringIPv6(ctx)
	if err != nil {
		return err
	}
	for _, item := range terminalMonitoringIpv6.Data {
		err := SyncIkuaiMonitorLanipItem(ctx, account, item, ikuaimonitorlanip.IPVersion6)
		if err != nil {
			coreLogger.ErrorContext(ctx, "同步 终端监控 IPv6 失败",
				slog.Any("err", err),
			)
		}
	}

	return nil
}
