package types

import (
	"ikuai/internal/ent"
	"time"
)

// MonitorAdGuardHomeRequest AdGuardHome DNS 审计页面 请求结构
type MonitorAdGuardHomeRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorAdGuardHomeResponse AdGuardHome DNS 审计页面 响应结构
type MonitorAdGuardHomeResponse struct {
	CommonPageResponse[any, any]                            // 分页
	UpdateTime                   time.Time                  // 更新时间
	Accounts                     []*ent.AdGuardHomeAccount  // 账号列表
	CurrentAccountID             uint64                     // 当前选中的账号ID
	Queries                      []*ent.AdGuardHomeDnsQuery // AdGuardHome DNS查询次数
}
