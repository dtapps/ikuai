package types

import (
	"ikuai/internal/ent"
	"time"
)

// MonitorDNSRequest 爱快 DNS 审计页面 请求结构
type MonitorDNSRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorDNSResponse 爱快 DNS 审计页面 响应结构
type MonitorDNSResponse struct {
	CommonPageResponse[any, any]                       // 分页
	UpdateTime                   time.Time             // 更新时间
	Accounts                     []*ent.Account        // 账号列表
	CurrentAccountID             uint64                // 当前选中的账号ID
	DnsTotal                     *ent.DnsDnsCacheTotal // 网络配置 DNS服务 累计请求次数
	DnsLogs                      []*ent.DnsDnsCache    // 网络配置 DNS服务 每日请求次数
}
