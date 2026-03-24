package types

import (
	"ikuai/internal/ent"
)

// MonitorSmartDNSRequest SmartDNS DNS 审计 请求结构
type MonitorSmartDNSRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorSmartDNSResponse SmartDNS DNS 审计 响应结构
type MonitorSmartDNSResponse struct {
	CommonPageResponse[ent.SmartDnsDailyStats, any]                           // 分页
	TaskInfo                                        TaskInfoResponse          // 任务信息
	Accounts                                        []*ent.SmartDnsAccount    // 账号列表
	AccountCount                                    int64                     // 账号总数
	CurrentAccountID                                uint64                    // 当前选中的账号ID
	TotalDnsQueryStats                              *ent.SmartDnsStatsTotal   // SmartDNS 累计DNS查询次数
	TodayDnsQueryStats                              *ent.SmartDnsDailyStats   // SmartDNS 今天DNS查询次数
	DailyDnsQueryStats                              []*ent.SmartDnsDailyStats // SmartDNS 每日DNS查询次数
}

// MonitorSmartDNSAnalysisRequest SmartDNS 深度分析 请求结构
type MonitorSmartDNSAnalysisRequest struct {
	CommonPageRequest
	ActiveTab        string `json:"tab,omitempty" form:"tab,omitempty" default:"client"`          // 当前选中的tab
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorSmartDNSAnalysisResponse SmartDNS 深度分析 响应结构
type MonitorSmartDNSAnalysisResponse struct {
	CommonPageResponse[any, any]                          // 分页
	TaskInfo                     TaskInfoResponse         // 任务信息
	Accounts                     []*ent.SmartDnsAccount   // 账号列表
	AccountCount                 int64                    // 账号总数
	ActiveTab                    string                   // 当前选中的tab
	CurrentAccountID             uint64                   // 当前选中的账号ID
	ClientTops                   []*ent.SmartDnsClientTop // SmartDNS 客户端Top
	DomainTops                   []*ent.SmartDnsDomainTop // SmartDNS 域名Top
	MaxCount                     int64                    // 最大查询次数
	MaxCountAPIValue             int64                    // 最大查询次数（API返回值）
	Devices                      []*ent.IkuaiMonitorLanip // 监控中心 终端监控
}
