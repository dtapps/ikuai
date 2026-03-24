package types

import (
	"ikuai/internal/ent"
)

// MonitorDevicesRequest 终端监控页面 请求结构
type MonitorDevicesRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorDevicesResponse 终端监控页面 响应结构
type MonitorDevicesResponse struct {
	CommonPageResponse[any, any]                          // 分页
	TaskInfo                     TaskInfoResponse         // 任务信息
	Accounts                     []*ent.IkuaiAccount      // 账号列表
	AccountCount                 int64                    // 账号总数
	CurrentAccountID             uint64                   // 当前选中的账号ID
	Devices                      []*ent.IkuaiMonitorLanip // 监控中心 终端监控
}
