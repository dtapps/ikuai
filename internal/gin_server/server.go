package gin_server

import (
	"log/slog"
	"net/http"
	"sync"

	"ikuai/internal/gin_middleware"
	"ikuai/internal/helper/gin_slog"

	"github.com/gin-gonic/gin"
)

// Config Gin 服务所需的配置参数
type Config struct {
	Debug   bool   // 是否开启调试模式
	Version string // 版本号
}

// GinServerManager Gin 服务管理器
type GinServerManager struct {
	engine *gin.Engine  // Gin 引擎实例
	server *http.Server // HTTP 服务器实例
	logger *slog.Logger // 日志记录器
	config Config       // Gin 服务配置参数
}

var (
	instance *GinServerManager
	once     sync.Once
)

// GetManager 获取单例（方便优雅关闭时调用）
func NewManager(logger *slog.Logger, cfg Config) *GinServerManager {
	once.Do(func() {
		if logger == nil {
			logger = slog.Default()
		}
		instance = &GinServerManager{
			logger: logger,
			config: cfg,
		}
	})
	return instance
}

// initServer 初始化 Gin 服务
func (m *GinServerManager) initServer() {

	if m.logger != nil {
		// 禁用控制台颜色
		gin.DisableConsoleColor()
		// 配置gin日志输出到slog
		gin.DefaultWriter = gin_slog.NewSlogWriter(m.logger)
		gin.DefaultErrorWriter = gin_slog.NewSlogWriter(m.logger)
	} else {
		// 强制控制台颜色
		gin.ForceConsoleColor()
	}

	// 配置调试模式
	if m.config.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建Gin引擎
	// m.engine = gin.Default()
	m.engine = gin.New()

	// 配置 日志 中间件
	m.engine.Use(gin.Logger())

	// 配置 恢复 中间件
	m.engine.Use(gin_middleware.RecoveryMiddleware(m.logger, true))

	// 配置 请求ID 中间件
	m.engine.Use(gin_middleware.RequestIDMiddleware())

	// 配置 Gzip 压缩 中间件
	m.engine.Use(gin_middleware.CORSMiddleware(m.logger))

	// 配置 CORS 中间件
	m.engine.Use(gin_middleware.GzipMiddleware())

}

// GetServer 获取 Gin 服务，方便其他服务使用
func (m *GinServerManager) GetServer() *gin.Engine {
	if m.engine == nil {
		m.initServer()
	}
	return m.engine
}
