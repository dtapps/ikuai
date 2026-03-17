package main

import (
	"context"
	"embed"
	"fmt"
	"ikuai/internal/core"
	"ikuai/internal/gin_server"
	"ikuai/internal/global"
	"ikuai/internal/helper/sys_env"
	"ikuai/internal/initialize"
	"ikuai/internal/manager/mixed_manager"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/go-co-op/gocron/v2"
)

//go:embed templates static
var embeddedFiles embed.FS

func main() {

	// 全局 Panic 捕获
	defer func() {
		if r := recover(); r != nil {
			// 获取堆栈信息
			buf := make([]byte, 4096)
			n := runtime.Stack(buf, false)
			stackInfo := string(buf[:n])

			// 格式化错误消息
			errMsg := fmt.Sprintf("%v", r)

			// 使用标准 slog 记录到控制台/文件（此时 global 变量可能不可靠，用标准 slog 最稳）
			slog.Error("🔥 系统触发致命崩溃 (Panic)",
				slog.String("err", errMsg),
				slog.String("stack", stackInfo),
			)

			// 给日志留一点写入时间
			time.Sleep(time.Second)
			os.Exit(1)
		}
	}()

	// 创建上下文
	ctx := context.Background()

	initialize.InitSLog("backend")       // 初始化 日志
	initialize.InitEntSLog("backend")    // 初始化 ent 日志
	initialize.InitGocronSLog("backend") // 初始化 gocron 日志
	initialize.InitGinSLog("backend")    // 初始化 gin 日志
	initialize.InitHttpSLog("backend")   // 初始化 HTTP 日志记录器
	initialize.EnsureDefaultSLog()       // 确保日志不为 nil

	initialize.InitEntDb(ctx, global.GvaEntSlog)       // 初始化 业务数据库
	initialize.InitEntLogDb(ctx, global.GvaEntLogSlog) // 初始化 日志数据库

	initialize.InitEntHttpLog(global.GvaHttpSlog) // 初始化 HTTP 日志记录器

	initialize.InitGoCron(ctx, global.GvaGocronSlog) // 初始化 GoCron 调度器

	// initialize.MigrateOldData(ctx, global.GvaEntSlog) // 迁移旧数据

	// 打印
	slog.InfoContext(ctx, "服务启动",
		slog.String("version", global.Version),
		slog.String("git_commit", global.GitCommit),
		slog.String("build_time", global.BuildTime),
	)

	// 创建 Gin 服务
	ginMgr := gin_server.NewManager(global.GvaGinSlog, gin_server.Config{
		Debug:   true,
		Version: global.Version,
	})

	// 初始化 Gin 资源、路由
	ginMgr.GetServer()
	ginMgr.InitResource(ctx, embeddedFiles)

	// 聚合所有路由注册
	ginMgr.InitRoutes()

	// 启动 混合 服务
	mixedMgr := mixed_manager.NewMixedServerManager(
		sys_env.GvaEnv.SERVER_ADDR,
		ginMgr,
		global.GvaSlog,
	)
	go mixedMgr.Run(ctx)

	// 启动 GoCron 调度器
	initialize.StartGoCron(ctx, global.GvaGocronSlog)

	jobOptions := []gocron.JobOption{
		gocron.WithSingletonMode(gocron.LimitModeReschedule),
	}
	if sys_env.GvaEnv.TASK_RUN_IMMEDIATELY {
		jobOptions = append(
			jobOptions,
			gocron.WithStartAt(gocron.WithStartImmediately()),
		)
	}

	global.GvaGoCron.NewJob(
		gocron.DurationJob(15*time.Minute),
		gocron.NewTask(func() {
			err := core.StartSyncOr15Minute(ctx)
			if err != nil {
				slog.ErrorContext(ctx, "执行错误",
					slog.Any("err", err),
				)
			}
		}),
		jobOptions...,
	)

	global.GvaGoCron.NewJob(
		gocron.DurationJob(5*time.Minute),
		gocron.NewTask(func() {
			err := core.StartSyncOr5Minute(ctx)
			if err != nil {
				slog.ErrorContext(ctx, "执行错误",
					slog.Any("err", err),
				)
			}
		}),
		jobOptions...,
	)

	global.GvaGoCron.NewJob(
		gocron.DurationJob(30*time.Minute),
		gocron.NewTask(func() {
			err := core.StartSyncOr30Minute(ctx)
			if err != nil {
				slog.ErrorContext(ctx, "执行错误",
					slog.Any("err", err),
				)
			}
		}),
		jobOptions...,
	)

	global.GvaGoCron.NewJob(
		gocron.DurationJob(5*time.Minute),
		gocron.NewTask(func() {
			err := core.StartSyncOr5MinuteDetection(ctx)
			if err != nil {
				slog.ErrorContext(ctx, "执行错误",
					slog.Any("err", err),
				)
			}
		}),
		jobOptions...,
	)

	global.GvaGoCron.NewJob(
		gocron.DurationJob(15*time.Minute),
		gocron.NewTask(func() {
			err := core.StartSyncSmartDNSOr15Minute(ctx)
			if err != nil {
				slog.ErrorContext(ctx, "执行错误",
					slog.Any("err", err),
				)
			}
		}),
		jobOptions...,
	)

	global.GvaGoCron.NewJob(
		gocron.DurationJob(15*time.Minute),
		gocron.NewTask(func() {
			err := core.StartSyncAdGuardHomeOr15Minute(ctx)
			if err != nil {
				slog.ErrorContext(ctx, "执行错误",
					slog.Any("err", err),
				)
			}
		}),
		jobOptions...,
	)

	// 等待中断信号进行优雅关闭
	waitForShutdown()
}

// 优雅关闭函数
func waitForShutdown() {

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("收到退出信号，开始优雅关闭...")

	// 执行关闭流程
	gracefulShutdown()
}

var shutdownOnce sync.Once

// 优雅关闭实现
func gracefulShutdown() {

	shutdownOnce.Do(func() {
		slog.Info("开始优雅关闭所有服务...")

		// 创建上下文，设置超时时间为 30 秒
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// 创建 Gin 服务
		ginMgr := gin_server.NewManager(global.GvaGinSlog, gin_server.Config{})

		// 关闭 混合 服务
		mixedMgr := mixed_manager.NewMixedServerManager(
			sys_env.GvaEnv.SERVER_ADDR,
			ginMgr,
			global.GvaSlog,
		)
		go mixedMgr.Stop(ctx)

		// 关闭 GoCron 调度器
		initialize.CloseGoCron(ctx, global.GvaGocronSlog)

		// 关闭 业务数据库
		initialize.CloseEntDb(ctx, global.GvaEntSlog)

		// 关闭 日志数据库
		initialize.CloseEntLogDb(ctx, global.GvaEntLogSlog)

		slog.Info("所有资源已优雅关闭")
	})
}
