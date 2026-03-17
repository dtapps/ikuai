package types

import (
	"ikuai/internal/ent"
	"time"
)

// MonitorSmartDNSRequest 爱快 DNS 审计页面 请求结构
type MonitorSmartDNSRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty"` // 当前选中的账号ID
}

// MonitorSmartDNSResponse 爱快 DNS 审计页面 响应结构
type MonitorSmartDNSResponse struct {
	CommonPageResponse[any, any]                         // 分页
	UpdateTime                   time.Time               // 更新时间
	Accounts                     []*ent.SmartDnsAccount  // 账号列表
	CurrentAccountID             uint64                  // 当前选中的账号ID
	Queries                      []*ent.SmartDnsDnsQuery // SmartDNS DNS查询次数
}
