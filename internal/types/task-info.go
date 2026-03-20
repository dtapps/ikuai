package types

import "time"

// TaskInfoRequest 任务信息 请求结构
type TaskInfoRequest struct {
	Name string // 任务名称
}

// TaskInfoResponse 任务信息 响应结构
type TaskInfoResponse struct {
	LastRunTime time.Time `json:"last_run_time"` // 任务上次运行时间
	NextRunTime time.Time `json:"next_run_time"` // 任务下次运行时间
	Status      string    `json:"status"`        // 任务状态
}
