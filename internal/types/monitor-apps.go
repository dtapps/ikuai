package types

import (
	"ikuai/internal/ent"
	"time"
)

// MonitorAppsResponse 应用流量监控数据
type MonitorAppsResponse struct {
	Apps []*ent.MonitorAppFlowProto3List
	Now  time.Time
}
