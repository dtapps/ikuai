package types

import (
	"ikuai/internal/ent"
)

// MonitorAppsRequest 应用流量监控页面 请求结构
type MonitorAppsRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorAppsResponse 应用流量监控数据
type MonitorAppsResponse struct {
	CommonPageResponse[any, any]                                      // 分页
	TaskInfo                     TaskInfoResponse                     // 任务信息
	Accounts                     []*ent.IkuaiAccount                  // 账号列表
	AccountCount                 int64                                // 账号总数
	CurrentAccountID             uint64                               // 当前选中的账号ID
	Apps                         []*ent.IkuaiMonitorAppFlowProto3List // 应用流量列表
}
