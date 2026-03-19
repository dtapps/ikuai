package gocron_slog

import (
	"log/slog"

	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
)

// 任务开始前
func BeforePeriodicListener(logger *slog.Logger) gocron.EventListener {
	return gocron.BeforeJobRuns(func(jobID uuid.UUID, jobName string) {
		logger.Info("开始执行",
			slog.String("id", jobID.String()),
			slog.String("name", jobName),
		)
	})
}

// 任务结束后
func AfterPeriodicListener(logger *slog.Logger) gocron.EventListener {
	return gocron.AfterJobRuns(func(jobID uuid.UUID, jobName string) {
		logger.Info("执行结束",
			slog.String("id", jobID.String()),
			slog.String("name", jobName),
		)
	})
}

// 任务异常时
func PanicPeriodicListener(logger *slog.Logger) gocron.EventListener {
	return gocron.AfterJobRunsWithPanic(func(jobID uuid.UUID, jobName string, recoverData any) {
		logger.Error("执行异常",
			slog.String("id", jobID.String()),
			slog.String("name", jobName),
			slog.Any("err", recoverData),
		)
	})
}
