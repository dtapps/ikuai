package types

import (
	"ikuai/internal/ent"
)

// MonitorAdGuardHomeRequest AdGuardHome DNS 审计 请求结构
type MonitorAdGuardHomeRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorAdGuardHomeResponse AdGuardHome DNS 审计 响应结构
type MonitorAdGuardHomeResponse struct {
	CommonPageResponse[ent.AdGuardHomeDailyStats, any]                              // 分页
	TaskInfo                                           TaskInfoResponse             // 任务信息
	Accounts                                           []*ent.AdGuardHomeAccount    // 账号列表
	AccountCount                                       int64                        // 账号总数
	CurrentAccountID                                   uint64                       // 当前选中的账号ID
	TotalDnsQueryStats                                 *ent.AdGuardHomeStatsTotal   // AdGuardHome 累计DNS查询次数
	TodayDnsQueryStats                                 *ent.AdGuardHomeDailyStats   // AdGuardHome 今天DNS查询次数
	DailyDnsQueryStats                                 []*ent.AdGuardHomeDailyStats // AdGuardHome 每日DNS查询次数
}

// MonitorAdGuardHomeAnalysisRequest SmartDNS 深度分析 请求结构
type MonitorAdGuardHomeAnalysisRequest struct {
	CommonPageRequest
	ActiveTab        string `json:"tab,omitempty" form:"tab,omitempty" default:"client"`          // 当前选中的tab
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorAdGuardHomeAnalysisResponse SmartDNS 深度分析 响应结构
type MonitorAdGuardHomeAnalysisResponse struct {
	CommonPageResponse[any, any]                             // 分页
	TaskInfo                     TaskInfoResponse            // 任务信息
	Accounts                     []*ent.AdGuardHomeAccount   // 账号列表
	AccountCount                 int64                       // 账号总数
	ActiveTab                    string                      // 当前选中的tab
	CurrentAccountID             uint64                      // 当前选中的账号ID
	ClientTops                   []*ent.AdGuardHomeClientTop // AdGuardHome 客户端Top
	DomainTops                   []*ent.AdGuardHomeDomainTop // AdGuardHome 域名Top
	MaxCount                     int64                       // 最大查询次数
	MaxCountAPIValue             int64                       // 最大查询次数（API返回值）
	Devices                      []*ent.IkuaiMonitorLanip    // 监控中心 终端监控
}
