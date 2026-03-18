package gocron_slog

import (
	"log/slog"

	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
)

// SlogLogger 实现 gocron 的 Logger 接口
type SlogLogger struct {
	logger *slog.Logger
}

func NewSlogLogger(logger *slog.Logger) *SlogLogger {
	return &SlogLogger{logger: logger}
}

func (l *SlogLogger) Debug(msg string, keysAndValues ...any) {
	l.logger.Debug(msg, keysAndValues...)
}

func (l *SlogLogger) Info(msg string, keysAndValues ...any) {
	l.logger.Info(msg, keysAndValues...)
}

func (l *SlogLogger) Warn(msg string, keysAndValues ...any) {
	l.logger.Warn(msg, keysAndValues...)
}

func (l *SlogLogger) Error(msg string, keysAndValues ...any) {
	l.logger.Error(msg, keysAndValues...)
}

// [周期性]任务开始前
func BeforePeriodicListener(logger *slog.Logger) gocron.EventListener {
	return gocron.BeforeJobRuns(func(jobID uuid.UUID, jobName string) {
		logger.Info("[周期性] 开始执行",
			slog.String("id", jobID.String()),
			slog.String("name", jobName),
		)
	})
}

// [周期性]任务结束后
func AfterPeriodicListener(logger *slog.Logger) gocron.EventListener {
	return gocron.AfterJobRuns(func(jobID uuid.UUID, jobName string) {
		logger.Info("[周期性] 执行结束",
			slog.String("id", jobID.String()),
			slog.String("name", jobName),
		)
	})
}

// [周期性]任务异常时
func PanicPeriodicListener(logger *slog.Logger) gocron.EventListener {
	return gocron.AfterJobRunsWithPanic(func(jobID uuid.UUID, jobName string, recoverData any) {
		logger.Error("执行异常",
			slog.String("id", jobID.String()),
			slog.String("name", jobName),
			slog.Any("err", recoverData),
		)
	})
}
