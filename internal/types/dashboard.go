package types

import (
	"ikuai/internal/ent"
	"time"
)

// DashboardResponse 仪表盘数据
type DashboardResponse struct {
	Apps []*ent.MonitorAppFlowProto3List
	Now  time.Time
}
