package types

import (
	"ikuai/internal/ent"
	"time"
)

// MonitorAdGuardHomeRequest AdGuardHome DNS 审计 请求结构
type MonitorAdGuardHomeRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorAdGuardHomeResponse AdGuardHome DNS 审计 响应结构
type MonitorAdGuardHomeResponse struct {
	CommonPageResponse[any, any]                            // 分页
	UpdateTime                   time.Time                  // 更新时间
	Accounts                     []*ent.AdGuardHomeAccount  // 账号列表
	CurrentAccountID             uint64                     // 当前选中的账号ID
	TotalDnsQueryStats           *ent.AdGuardHomeDnsQuery   // AdGuardHome 累计DNS查询次数
	TodayDnsQueryStats           *ent.AdGuardHomeDnsQuery   // AdGuardHome 今天DNS查询次数
	DailyDnsQueryStats           []*ent.AdGuardHomeDnsQuery // AdGuardHome 每日DNS查询次数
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
	UpdateTime                   time.Time                   // 更新时间
	Accounts                     []*ent.AdGuardHomeAccount   // 账号列表
	ActiveTab                    string                      // 当前选中的tab
	CurrentAccountID             uint64                      // 当前选中的账号ID
	ClientTops                   []*ent.AdGuardHomeClientTop // AdGuardHome 客户端Top
	DomainTops                   []*ent.AdGuardHomeDomainTop // AdGuardHome 域名Top
	MaxCount                     int64                       // 最大查询次数
	MaxCountAPIValue             int64                       // 最大查询次数（API返回值）
	Devices                      []*ent.MonitorLanip         // 监控中心 终端监控
}
