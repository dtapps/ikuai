package go_cron

import (
	"ikuai/internal/global"
	"ikuai/internal/types"

	"github.com/go-co-op/gocron/v2"
)

// GetAllJobs 获取所有任务
func GetAllJobs() []gocron.Job {
	return global.GvaGoCron.Jobs()
}

// GetJobByName 根据名称获取任务
func GetJobByName(name string) gocron.Job {
	for _, job := range GetAllJobs() {
		if job.Name() == name {
			return job
		}
	}
	return nil
}

// GetJobByNameFormat 根式化任务信息
func GetJobByNameFormat(name string) types.TaskInfoResponse {
	job := GetJobByName(name)
	if job == nil {
		return types.TaskInfoResponse{
			Status: "NotFound",
		}
	}
	lastRun, _ := job.LastRunStartedAt()
	nextRun, _ := job.NextRun()
	return types.TaskInfoResponse{
		Status:      "Running",
		LastRunTime: lastRun,
		NextRunTime: nextRun,
	}
}
