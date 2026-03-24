package types

import (
	"ikuai/internal/ent"
)

// MonitorDNSRequest 系统 DNS 审计 请求结构
type MonitorDNSRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorDNSResponse 系统 DNS 审计 响应结构
type MonitorDNSResponse struct {
	CommonPageResponse[any, any]                            // 分页
	TaskInfo                     TaskInfoResponse           // 任务信息
	Accounts                     []*ent.IkuaiAccount        // 账号列表
	AccountCount                 int64                      // 账号总数
	CurrentAccountID             uint64                     // 当前选中的账号ID
	TotalDnsQueryStats           *ent.IkuaiDnsDnsCacheTotal // 网络配置 DNS服务 累计请求次数
	TodayDnsQueryStats           *ent.IkuaiDnsDnsCacheTotal // 网络配置 DNS服务 今天请求次数
	DailyDnsQueryStats           []*ent.IkuaiDnsDnsCache    // 网络配置 DNS服务 每日请求次数
}
