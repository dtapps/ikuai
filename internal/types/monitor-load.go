package types

import (
	"ikuai/internal/ent"
	"time"
)

// MonitorLoadRequest 系统负载监控页面 请求结构
type MonitorLoadRequest struct {
	CommonPageRequest
	CurrentAccountID uint64 `json:"account_id,omitempty" form:"account_id,omitempty" default:"0"` // 当前选中的账号ID
}

// MonitorLoadResponse 系统负载监控页面 响应结构
type MonitorLoadResponse struct {
	CommonPageResponse[any, any]                                // 分页
	UpdateTime                   time.Time                      // 更新时间
	Accounts                     []*ent.Account                 // 账号列表
	CurrentAccountID             uint64                         // 当前选中的账号ID
	ConnTodayStats               *ent.MonitorSystemConnNum      // 监控中心 负载监控 网络连接数 今天
	TerminalTodayStats           *ent.MonitorSystemOnTerminal   // 监控中心 负载监控 在线终端 今天
	RateTodayStats               *ent.MonitorSystemRateStat     // 监控中心 负载监控 总转发包数/网络负载 今天
	ConnDailyStats               []*ent.MonitorSystemConnNum    // 监控中心 负载监控 网络连接数 每日
	TerminalDailyStats           []*ent.MonitorSystemOnTerminal // 监控中心 负载监控 在线终端 每日
	RateDailyStats               []*ent.MonitorSystemRateStat   // 监控中心 负载监控 总转发包数/网络负载 每日
}
