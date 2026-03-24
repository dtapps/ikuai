package types

import (
	"ikuai/internal/ent"
)

// MonitorLoadRequest 系统负载监控 请求结构
type MonitorLoadRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorLoadResponse 系统负载监控 响应结构
type MonitorLoadResponse struct {
	CommonPageResponse[any, any]                               // 分页
	TaskInfo                     TaskInfoResponse              // 任务信息
	Accounts                     []*ent.IkuaiAccount           // 账号列表
	AccountCount                 int64                         // 账号总数
	CurrentAccountID             uint64                        // 当前选中的账号ID
	TodaySystemLoadStats         *ent.IkuaiMonitorSystemLoad   // 监控中心 负载监控 总转发包数/网络负载/网络连接数/在线终端 今天
	DailySystemLoadStats         []*ent.IkuaiMonitorSystemLoad // 监控中心 负载监控 总转发包数/网络负载/网络连接数/在线终端 每日
}
