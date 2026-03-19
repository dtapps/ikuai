package ikuai

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/spf13/cast"
)

// 通用数据查询方法（对应 Action/call）
func (c *IKuaiClient) ActionCall(ctx context.Context, action string, funcName string, params map[string]any) (*APIResponse, error) {
	body := CommonRequest{
		Action:   action,
		FuncName: funcName,
		Param:    params,
	}

	result := &APIResponse{}

	// 发送请求
	resp, err := c.R().
		SetBody(body).
		SetResult(result).
		SetContext(ctx).
		Post("Action/call")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return result, fmt.Errorf("api status failed: %v", resp.Status())
	}

	return result, nil
}

type DNSCacheItem struct {
	Date     any   `json:"date"`
	Hit      int64 `json:"hit"`
	ID       int64 `json:"id"`
	Miss     int64 `json:"miss"`
	Request  int64 `json:"request"`
	SaveTime int64 `json:"save_time"`
}

type DNSCache struct {
	Data  []DNSCacheItem `json:"data"`
	Total int64          `json:"total"`
}

// DNS缓存状态
// /login#/networkConfiguration/dnsService
func (c *IKuaiClient) GetDNSCache(ctx context.Context) (*DNSCache, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"dns",
		map[string]any{
			"TYPE": "dns_cache,dns_cache_total",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &DNSCache{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 实时流表
// /login#/advancedService/toolkit/flowTable
func (c *IKuaiClient) GetFlowTable(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"collect_conn",
		map[string]any{
			"TYPE":   "conn",
			"limit":  "",
			"maxnum": 1000,
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 安全中心 行为记录 网址浏览记录
// /login#/securityCenter/behaviorRecord
func (c *IKuaiClient) GetURLBrowseRecord(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"audit_url_log",
		map[string]any{
			"TYPE":  "data",
			"limit": "0,1000",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 安全中心 行为记录 IM记录
// /login#/securityCenter/behaviorRecord
func (c *IKuaiClient) GetIMRecord(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"audit_im_log",
		map[string]any{
			"ORDER":    "desc",
			"ORDER_BY": "date_time",
			"TYPE":     "total,data",
			"limit":    "0,1000",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 安全中心 行为记录 终端上下线记录
// /login#/securityCenter/behaviorRecord
func (c *IKuaiClient) GetTerminalOnlineRecord(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"audit_terminal_log",
		map[string]any{
			"ORDER":    "desc",
			"ORDER_BY": "timestamp",
			"TYPE":     "total,data",
			"limit":    "0,1000",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type LoadMonitoringItemConnNum struct {
	ConnNum   any   `json:"conn_num"`
	Timestamp int64 `json:"timestamp"`
}
type LoadMonitoringItemOnTerminal struct {
	OnTerminal any   `json:"on_terminal"`
	Timestamp  int64 `json:"timestamp"`
}

type LoadMonitoring struct {
	ConnNum    []LoadMonitoringItemConnNum    `json:"conn_num"`
	OnTerminal []LoadMonitoringItemOnTerminal `json:"on_terminal"`
}

// 监控中心 负载监控
// /login#/monitoringCenter/loadMonitoring
func (c *IKuaiClient) GetLoadMonitoring(ctx context.Context, datetype string) (*LoadMonitoring, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_system",
		map[string]any{
			// "TYPE":       "cpu,memory,disk_space_used,on_terminal,conn_num",
			"TYPE":       "on_terminal,conn_num",
			"datetype":   datetype,
			"end_time":   "",
			"math":       "max",
			"start_time": "",
			"time_range": "",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &LoadMonitoring{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

type GetLoadMonitoringRateStatItem struct {
	Timestamp   int64 `json:"timestamp"`
	MaxUpload   int64 `json:"max_upload"`
	MaxDownload int64 `json:"max_download"`
	RxPackages  int64 `json:"rx_packages"`
	TxPackages  int64 `json:"tx_packages"`
}

type GetLoadMonitoringRateStat struct {
	RateStat []GetLoadMonitoringRateStatItem `json:"rate_stat"`
}

// 监控中心 负载监控
// /login#/monitoringCenter/loadMonitoring
func (c *IKuaiClient) GetLoadMonitoringRateStat(ctx context.Context, datetype string) (*GetLoadMonitoringRateStat, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_system",
		map[string]any{
			"TYPE":       "rate_stat",
			"datetype":   datetype,
			"end_time":   "",
			"math":       "max",
			"start_time": "",
			"time_range": "",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &GetLoadMonitoringRateStat{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

type TerminalMonitoringitem struct {
	AcGid        int64  `json:"ac_gid"`
	Apmac        string `json:"apmac"`
	Apname       string `json:"apname"`
	AuthType     int64  `json:"auth_type"`
	Bssid        string `json:"bssid"`
	Channel      string `json:"channel"`
	ClientModel  string `json:"client_model"`
	ClientType   string `json:"client_type"`
	ClientTypeID int64  `json:"client_typeid"`
	ClientVendor string `json:"client_vendor"`
	Comment      string `json:"comment"`
	Termname     string `json:"termname"`
	ConnectNum   int64  `json:"connect_num"`
	DeviceIcon   string `json:"device_icon"`
	DeviceType   string `json:"device_type"`
	Download     int64  `json:"download"`
	Downrate     string `json:"downrate"`
	DtalkName    string `json:"dtalk_name"`
	Enc          string `json:"enc"`
	Frequencies  string `json:"frequencies"`
	Hostname     string `json:"hostname"`
	ID           int64  `json:"id"`
	Interface    string `json:"interface"`
	IPAddr       string `json:"ip_addr"`
	IPAddrInt    int64  `json:"ip_addr_int"`
	IPv4GNames   string `json:"ipv4_gnames"`
	IPv6GNames   string `json:"ipv6_gnames"`
	LinkAddr     string `json:"link_addr"`
	Mac          string `json:"mac"`
	MacGNames    string `json:"mac_gnames"`
	PppType      string `json:"ppp_type"`
	Reject       int64  `json:"reject"`
	Signal       int64  `json:"signal"`
	Ssid         string `json:"ssid"`
	StaticStatus int64  `json:"static_status"`
	Timestamp    int64  `json:"timestamp"`
	TodayTotal   int64  `json:"today_total"`
	TotalDown    int64  `json:"total_down"`
	TotalUp      int64  `json:"total_up"`
	UplinkAddr   string `json:"uplink_addr"`
	UplinkDev    string `json:"uplink_dev"`
	Upload       int64  `json:"upload"`
	Uprate       string `json:"uprate"`
	Uptime       string `json:"uptime"`
	Username     string `json:"username"`
	VendorIcon   string `json:"vendor_icon"`
	VlanID       int64  `json:"vlan_id"`
	WebID        int64  `json:"webid"`
}

type TerminalMonitoring struct {
	Data  []TerminalMonitoringitem `json:"data"`
	Total int64                    `json:"total"`
}

// 监控中心 终端监控 IPv4
// /login#/monitoringCenter/terminalMonitoring
func (c *IKuaiClient) GetTerminalMonitoringIpv4(ctx context.Context) (*TerminalMonitoring, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_lanip",
		map[string]any{
			"FILTER1":  "frequencies,==,",
			"ORDER":    "desc",
			"ORDER_BY": "today_total",
			"TYPE":     "data,total",
			"limit":    "0,1000",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &TerminalMonitoring{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 监控中心 终端监控 IPv6
// /login#/monitoringCenter/terminalMonitoring
func (c *IKuaiClient) GetTerminalMonitoringIPv6(ctx context.Context) (*TerminalMonitoring, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_lanipv6",
		map[string]any{
			"ORDER":    "desc",
			"ORDER_BY": "today_total",
			"TYPE":     "data,total",
			"limit":    "0,1000",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &TerminalMonitoring{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

type IPv6LineMonitoringItem struct {
	ID            int64  `json:"id"`
	TotalDownload string `json:"total_download"`
	Interface     string `json:"interface"`
	Conn          int64  `json:"conn"`
	Upload        int64  `json:"upload"`
	Download      int64  `json:"download"`
	TotalUpload   string `json:"total_upload"`
}

type IPv6LineMonitoring struct {
	Total int                      `json:"total"`
	Data  []IPv6LineMonitoringItem `json:"data"`
}

// 线路监控 IPv6线路详情
// /login#/monitoringCenter/lineMonitoring
func (c *IKuaiClient) GetIPv6LineMonitoring(ctx context.Context) (*IPv6LineMonitoring, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"ipv6_stream",
		map[string]any{
			"ORDER":    "desc",
			"ORDER_BY": "id",
			"TYPE":     "total,data",
			"limit":    "0,500",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &IPv6LineMonitoring{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 线路监控 线路状态检测
// /login#/monitoringCenter/lineMonitoring
func (c *IKuaiClient) GetLineStatusCheck(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_iface",
		map[string]any{
			"TYPE": "iface_check",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type LineMonitoringItem struct {
	Interface   string `json:"interface"`
	Comment     string `json:"comment"`
	IpAddr      string `json:"ip_addr"`
	ConnectNum  string `json:"connect_num"`
	Upload      int64  `json:"upload"`
	Download    int64  `json:"download"`
	TotalUp     int64  `json:"total_up"`
	TotalDown   int64  `json:"total_down"`
	Updropped   int64  `json:"updropped"`
	Downdropped int64  `json:"downdropped"`
	Uppacked    int64  `json:"uppacked"`
	Downpacked  int64  `json:"downpacked"`
}

type LineMonitoring struct {
	IfaceStream []LineMonitoringItem `json:"iface_stream"`
}

// 线路监控 线路监控
// /login#/monitoringCenter/lineMonitoring
func (c *IKuaiClient) GetLineMonitoring(ctx context.Context) (*LineMonitoring, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_iface",
		map[string]any{
			"TYPE": "iface_stream",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &LineMonitoring{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

type ProtocolListItem struct {
	AppID      int64  `json:"appid"`
	Total      int64  `json:"total"`
	TotalUp    int64  `json:"total_up"`
	TotalDown  int64  `json:"total_down"`
	ConnCnt    int64  `json:"conn_cnt"`
	ID         int64  `json:"id"`
	Proto2Name string `json:"proto2_name"`
	Proto1Name string `json:"proto1_name"`
}

type ProtocolList struct {
	Data []ProtocolListItem `json:"data"`
}

// 行为洞察 协议列表
// /login#/monitoringCenter/protocolMonitoring
func (c *IKuaiClient) GetProtocolList(ctx context.Context) (*ProtocolList, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_app_flow",
		map[string]any{
			"ORDER":    "desc",
			"ORDER_BY": "total",
			"TYPE":     "proto3_list",
			"limit":    "",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &ProtocolList{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

const protocolMappingCacheKey = "protocol_mapping_v1" // 缓存 Key

// 行为洞察 协议对照
// /login#/monitoringCenter/protocolMonitoring
func (c *IKuaiClient) GetProtocolMapping(ctx context.Context) (map[string]string, error) {
	// 1. 尝试直接从缓存获取 (快速路径)
	item := c.protocolCache.Get(protocolMappingCacheKey)
	if item != nil {
		c.logger.DebugContext(ctx, "从缓存里成功获取到协议映射")
		return item.Value(), nil
	}

	// 2. 缓存未命中，使用 singleflight 合并并发请求
	// Do 方法保证同一时间只有一个 goroutine 执行 fn
	v, err, _ := c.sf.Do(protocolMappingCacheKey, func() (any, error) {
		// 再次检查缓存！(Double Check)
		// 防止在等待 singleflight 锁的时候，其他协程已经写入了缓存
		if item := c.protocolCache.Get(protocolMappingCacheKey); item != nil {
			return item.Value(), nil
		}

		// 执行实际网络请求
		c.logger.DebugContext(ctx, "准备从接口获取协议映射，并缓存到本地缓存...")

		var res map[string]string
		_, err := c.R().
			SetResult(&res).
			SetContext(ctx).
			Get("/json/protocols_appid_cn.json")

		if err != nil {
			return nil, fmt.Errorf("从接口获取协议映射失败: %w", err)
		}
		if len(res) == 0 {
			return nil, fmt.Errorf("从接口获取协议映射失败")
		}

		// 写入缓存
		c.protocolCache.Set(protocolMappingCacheKey, res, 12*time.Hour)

		c.logger.DebugContext(ctx, "从接口成功获取到协议映射并缓存到本地缓存",
			slog.Int("count", len(res)),
		)
		return res, nil
	})
	if err != nil {
		c.logger.ErrorContext(ctx, "从接口获取协议映射失败",
			slog.Any("err", err),
		)
		return nil, err
	}

	return v.(map[string]string), nil
}

// 行为洞察 协议分类流量
// /login#/monitoringCenter/protocolMonitoring
func (c *IKuaiClient) GetProtocolCategoryTraffic(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_app_flow",
		map[string]any{
			"TYPE": "proto1_flow",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 行为洞察 协议分类连接数
// /login#/monitoringCenter/protocolMonitoring
func (c *IKuaiClient) GetProtocolCategoryConn(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_app_flow",
		map[string]any{
			"TYPE": "proto1_cur_flow",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type WANList struct {
	Interface [][]string `json:"interface"`
}

// 系统概览 WAN列表
// /login#/systemOverview
func (c *IKuaiClient) GetWANList(ctx context.Context) (*WANList, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"homepage",
		map[string]any{
			"TYPE": "interface",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &WANList{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

type WANInfo struct {
	WanStat struct {
		Interface       string `json:"interface"`
		ParentInterface string `json:"parent_interface"`
		IpAddr          string `json:"ip_addr"`
		Gateway         string `json:"gateway"`
		Internet        string `json:"internet"`
		Updatetime      string `json:"updatetime"`
		AutoSwitch      string `json:"auto_switch"`
		Result          string `json:"result"`
		Errmsg          string `json:"errmsg"`
		Comment         string `json:"comment"`
		Isp             string `json:"isp"`
		Rtt             string `json:"rtt"`
		Total           int64  `json:"total"`
	} `json:"wan_stat"`
	Upload   float64 `json:"upload"`
	Download float64 `json:"download"`
}

// 系统概览 WAN信息
// /login#/systemOverview
func (c *IKuaiClient) GetWANInfo(ctx context.Context, wanName string) (*WANInfo, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"homepage",
		map[string]any{
			"TYPE":      "wan_stat,wan_speed",
			"ifname":    wanName,
			"interface": wanName,
		},
	)
	if err != nil {
		return nil, err
	}
	result := &WANInfo{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 系统概览 应用/协议流量排行榜
// /login#/systemOverview
func (c *IKuaiClient) GetProtocolTrafficRanking(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"homepage",
		map[string]any{
			"ORDER":    "desc",
			"ORDER_BY": "total",
			"TYPE":     "proto3_list,proto3_list_total_flow",
			"limit":    "0,20",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 系统概览 终端流量排行榜
// /login#/systemOverview
func (c *IKuaiClient) GetTerminalTrafficRanking(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"homepage",
		map[string]any{
			"ORDER":    "desc",
			"ORDER_BY": "sum_total",
			"TYPE":     "terminal,terminal_total_flow",
			"limit":    "0,20",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 系统概览 终端数量
// /login#/systemOverview
func (c *IKuaiClient) GetTerminalCount(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"homepage",
		map[string]any{
			"TYPE":     "on_terminal",
			"datetype": "day-5min",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type Ipv6LanDataAndLanTotal struct {
	LanData []struct {
		ID        int64  `json:"id"`
		Enabled   string `json:"enabled"`
		Tagname   string `json:"tagname"`
		Interface string `json:"interface"`
		Parent    string `json:"parent"`
		Internet  string `json:"internet"`
		Ipv6Addr  string `json:"ipv6_addr"`
		Dhcpv6    int    `json:"dhcpv6"`
		UseDns6   int    `json:"use_dns6"`
		Ipv6Dns1  string `json:"ipv6_dns1"`
		Ipv6Dns2  string `json:"ipv6_dns2"`
		PrefixLen string `json:"prefix_len"`
		RaFlags   string `json:"ra_flags"`
		RaStatic  int    `json:"ra_static"`
		RaMtuSet  int    `json:"ra_mtu_set"`
		RaMtu     int64  `json:"ra_mtu"`
		LeaseTime string `json:"leasetime"`
		Linkaddr  string `json:"linkaddr"`
	} `json:"lan_data"`
	LanTotal int64 `json:"lan_total"`
}

// 网络配置 内外网设置 IPv6设置 内网设置
// /login#/networkConfiguration/internalAndExternalNetworkSettings
func (c *IKuaiClient) GetIpv6LanDataAndLanTotal(ctx context.Context) (*Ipv6LanDataAndLanTotal, error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"ipv6",
		map[string]any{
			"TYPE":  "lan_data,lan_total",
			"limit": "0,500",
		},
	)
	if err != nil {
		return nil, err
	}
	result := &Ipv6LanDataAndLanTotal{}
	err = resp.UnmarshalResults(result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 网络配置 内外网设置 IPv6设置 内网设置 停用
// /login#/networkConfiguration/internalAndExternalNetworkSettings
func (c *IKuaiClient) GetIpv6LanDataAndLanTotalDisabled(ctx context.Context, id int64) error {
	resp, err := c.ActionCall(
		ctx,
		"down",
		"ipv6",
		map[string]any{
			"id": cast.ToString(id),
		},
	)
	if err != nil {
		return err
	}
	if resp.Code != 0 {
		return fmt.Errorf("code: %d, msg: %s", resp.Code, resp.Msg)
	}
	return nil
}

// 网络配置 内外网设置 IPv6设置 内网设置 开启
// /login#/networkConfiguration/internalAndExternalNetworkSettings
func (c *IKuaiClient) GetIpv6LanDataAndLanTotalEnabled(ctx context.Context, id int64) error {
	resp, err := c.ActionCall(
		ctx,
		"up",
		"ipv6",
		map[string]any{
			"id": cast.ToString(id),
		},
	)
	if err != nil {
		return err
	}
	if resp.Code != 0 {
		return fmt.Errorf("code: %d, msg: %s", resp.Code, resp.Msg)
	}
	return nil
}
