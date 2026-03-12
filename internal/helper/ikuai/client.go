package ikuai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"ikuai/internal/helper/sys_env"
	"log/slog"
	"net/http/cookiejar"
	"time"

	"github.com/spf13/cast"
	"golang.org/x/net/publicsuffix"
	"resty.dev/v3"
)

// 登录请求结构
type LoginRequest struct {
	Username string `json:"username"`
	Passwd   string `json:"passwd"`
	Pass     string `json:"pass"`
}

// 通用请求
type CommonRequest struct {
	Action   string         `json:"action"`
	FuncName string         `json:"func_name"`
	Param    map[string]any `json:"param"`
}

// 通用响应
type APIResponse struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Results json.RawMessage `json:"results"`
}

// 将 Results 解析到目标结构体
func (r *APIResponse) UnmarshalResults(v any) error {
	if r.Results == nil || len(r.Results) == 0 {
		return nil
	}
	return json.Unmarshal(r.Results, v)
}

// 爱快客户端
type IKuaiClient struct {
	*resty.Client
	BaseURL  string
	Username string
	Password string
	jar      *cookiejar.Jar
	logger   *slog.Logger
}

// NewIKuaiClient 创建一个新的 爱快 客户端
func NewIKuaiClient(ctx context.Context, baseURL string, username string, password string) (*IKuaiClient, error) {
	// 创建带 CookieJar 的 resty 客户端
	jar, err := cookiejar.New(&cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	})
	if err != nil {
		return nil, err
	}

	client := resty.New().
		SetBaseURL(baseURL).
		SetCookieJar(jar).
		SetHeader("Content-Type", "application/json").
		SetTimeout(30 * time.Second).
		SetDebug(sys_env.GvaEnv.DEBUG)

	return &IKuaiClient{
		Client:   client,
		BaseURL:  baseURL,
		Username: username,
		Password: password,
		jar:      jar,
		logger:   slog.With("component", "IKuai"),
	}, nil
}

// 登录方法
func (c *IKuaiClient) Login(ctx context.Context) error {

	// 尝试恢复缓存的 Cookie
	if c.loadCookies() {
		// 验证会话是否还有效
		ok, err := c.checkLoginStatus()
		if ok {
			c.logger.Info("使用缓存会话登录",
				slog.String("username", c.Username),
				slog.Any("err", err),
			)
			return nil
		}
		c.logger.Warn("缓存会话已过期，清理旧 Cookie 并重新登录...")
		c.jar, _ = cookiejar.New(&cookiejar.Options{
			PublicSuffixList: publicsuffix.List,
		})
		c.Client.SetCookieJar(c.jar)
	}

	// 准备登录参数
	passwd := md5String(c.Password)
	pass := base64.StdEncoding.EncodeToString([]byte("salt_11" + c.Password))

	result := &APIResponse{}

	// 登录请求
	_, err := c.R().
		SetBody(LoginRequest{
			Username: c.Username,
			Passwd:   passwd,
			Pass:     pass,
		}).
		SetResult(result).
		Post("Action/login")
	if err != nil {
		c.logger.Error("请求失败",
			slog.Any("err", err),
		)
		return fmt.Errorf("login request failed: %v", err)
	}

	if result.Code != 0 {
		c.logger.Error("登录失败",
			slog.Any("err", err),
		)
		return fmt.Errorf("login failed: code=%d, msg=%s", result.Code, result.Msg)
	}

	// 登录成功 → 保存 Cookie 缓存
	_ = c.saveCookies()
	fmt.Println("✅ 登录成功")

	return nil
}

// 通用数据查询方法（对应 Action/call）
func (c *IKuaiClient) ActionCall(ctx context.Context, action string, funcName string, params map[string]any) (*APIResponse, error) {
	body := CommonRequest{
		Action:   action,
		FuncName: funcName,
		Param:    params,
	}

	result := &APIResponse{}

	// 发送请求
	_, err := c.R().
		SetBody(body).
		SetResult(result).
		SetContext(ctx).
		Post("Action/call")
	if err != nil {
		return nil, fmt.Errorf("query request failed: %v", err)
	}

	return result, nil
}

type DNSCache struct {
	Data []struct {
		Date     any   `json:"date"`
		Hit      int64 `json:"hit"`
		ID       int64 `json:"id"`
		Miss     int64 `json:"miss"`
		Request  int64 `json:"request"`
		SaveTime int64 `json:"save_time"`
	} `json:"data"`
	Total int64 `json:"total"`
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
			"limit": "0,500",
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
			"limit":    "0,500",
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
			"limit":    "0,500",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type LoadMonitoring struct {
	ConnNum []struct {
		ConnNum   int64 `json:"conn_num"`
		Timestamp int64 `json:"timestamp"`
	} `json:"conn_num"`
	OnTerminal []struct {
		OnTerminal int64 `json:"on_terminal"`
		Timestamp  int64 `json:"timestamp"`
	} `json:"on_terminal"`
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

// 监控中心 终端监控 IPv4
// /login#/monitoringCenter/terminalMonitoring
func (c *IKuaiClient) GetTerminalMonitoringIpv4(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_lanip",
		map[string]any{
			"FILTER1":  "frequencies,==,",
			"ORDER":    "desc",
			"ORDER_BY": "today_total",
			"TYPE":     "data,total",
			"limit":    "0,500",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 监控中心 终端监控 IPv6
// /login#/monitoringCenter/terminalMonitoring
func (c *IKuaiClient) GetTerminalMonitoringIPv6(ctx context.Context) (result *APIResponse, err error) {
	resp, err := c.ActionCall(
		ctx,
		"show",
		"monitor_lanipv6",
		map[string]any{
			"ORDER":    "desc",
			"ORDER_BY": "today_total",
			"TYPE":     "data,total",
			"limit":    "0,500",
		},
	)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

type IPv6LineMonitoring struct {
	Total int `json:"total"`
	Data  []struct {
		ID            int64  `json:"id"`
		TotalDownload string `json:"total_download"`
		Interface     string `json:"interface"`
		Conn          int64  `json:"conn"`
		Upload        int64  `json:"upload"`
		Download      int64  `json:"download"`
		TotalUpload   string `json:"total_upload"`
	} `json:"data"`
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

type LineMonitoring struct {
	IfaceStream []struct {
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
	} `json:"iface_stream"`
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

type ProtocolList struct {
	Data []struct {
		AppID      int64  `json:"appid"`
		Total      int64  `json:"total"`
		TotalUp    int64  `json:"total_up"`
		TotalDown  int64  `json:"total_down"`
		ConnCnt    int64  `json:"conn_cnt"`
		ID         int64  `json:"id"`
		Proto2Name string `json:"proto2_name"`
		Proto1Name string `json:"proto1_name"`
	} `json:"data"`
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

// 行为洞察 协议对照
// /login#/monitoringCenter/protocolMonitoring
func (c *IKuaiClient) GetProtocolMapping(ctx context.Context) (result map[string]string, err error) {
	// 发送请求
	_, err = c.R().
		SetResult(&result).
		SetContext(ctx).
		Get("/json/protocols_appid_cn.json")
	if err != nil {
		return nil, fmt.Errorf("get protocol mapping failed: %v", err)
	}
	return result, nil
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
