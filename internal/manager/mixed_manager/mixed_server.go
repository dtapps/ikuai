package mixed_manager

import (
	"context"
	"errors"
	"ikuai/internal/gin_server"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type MixedServerManager struct {
	ginMgr *gin_server.GinServerManager
	server *http.Server
	logger *slog.Logger
	addr   string
}

var (
	instanceMixedServer *MixedServerManager
	onceMixedServer     sync.Once
)

// NewMixedServerManager 创建混合服务管理器实例
func NewMixedServerManager(addr string, ginMgr *gin_server.GinServerManager, logger *slog.Logger) *MixedServerManager {
	onceMixedServer.Do(func() {
		if logger == nil {
			logger = slog.Default()
		}
		instanceMixedServer = &MixedServerManager{
			addr:   addr,
			ginMgr: ginMgr,
			logger: logger,
		}
	})
	return instanceMixedServer
}

// GetMixedServerInstance 获取混合服务管理器单例
func GetMixedServerInstance() *MixedServerManager {
	return instanceMixedServer
}

// Run 同时启动 Gin 和 gRPC 在同一个端口
func (m *MixedServerManager) Run(ctx context.Context) {
	// 1. 获取两个实例
	ginEngine := m.ginMgr.GetServer()

	// 2. 构造分流处理器
	mixedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// gRPC 特征判断：HTTP/2 协议且 Content-Type 是 application/grpc
		if r.ProtoMajor == 2 && strings.HasPrefix(r.Header.Get("Content-Type"), "application/grpc") {
		} else {
			ginEngine.ServeHTTP(w, r)
		}
	})

	// 3. 配置支持 h2c 的 Server
	// HTTP/2 支持（含 h2c）通过 http.Server.Protocols / http.Server.HTTP2 配置，
	// 替代已废弃的 golang.org/x/net/http2.ConfigureServer（Go 1.24+ 原生支持）。
	m.server = &http.Server{
		Addr:    m.addr,
		Handler: mixedHandler,

		// 启用协议集：HTTP/1.1 + HTTP/2 + h2c（非 TLS 的 HTTP/2）
		Protocols: func() *http.Protocols {
			p := new(http.Protocols)
			p.SetHTTP1(true)
			p.SetHTTP2(true)
			p.SetUnencryptedHTTP2(true)
			return p
		}(),

		// HTTP/2 连接保活与流控参数
		HTTP2: &http.HTTP2Config{
			// 保活核心：30秒无数据则发 PING 探测（原 http2.Server.ReadIdleTimeout）
			SendPingTimeout: 30 * time.Second,
			// PING 响应超时：15秒没回应就断开（清理僵尸连接）
			PingTimeout: 15 * time.Second,
			// 可选：限制并发流
			MaxConcurrentStreams: 100,
		},

		// 应用层超时（必须配置）
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second, // 空闲连接保持时间（≥ Nginx proxy_read_timeout）

		// 可选：连接状态日志
		ConnState: func(conn net.Conn, state http.ConnState) {
			switch state {
			case http.StateClosed:
				m.logger.DebugContext(ctx, "连接正常关闭",
					slog.String("remote", conn.RemoteAddr().String()),
				)
			case http.StateHijacked:
				m.logger.WarnContext(ctx, "连接被劫持（如 WebSocket）",
					slog.String("remote", conn.RemoteAddr().String()),
				)
			}
		},
	}

	m.logger.InfoContext(ctx, "混合服务启动成功 (Gin + MCP + gRPC 共享端口)",
		slog.String("addr", m.addr),
	)

	// 4. 启动监听
	err := m.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		m.logger.ErrorContext(ctx, "混合服务运行失败",
			slog.Any("err", err),
		)
		panic(err)
	}
}

// Stop 优雅关闭所有关联服务
func (m *MixedServerManager) Stop(ctx context.Context) {
	if m.server != nil {
		m.logger.InfoContext(ctx, "混合服务正在优雅关闭...")

		// 关闭外层 HTTP Server
		err := m.server.Shutdown(ctx)
		if err != nil {
			m.logger.ErrorContext(ctx, "混合服务关闭失败",
				slog.Any("err", err),
			)
		}
	}

	m.logger.InfoContext(ctx, "混合服务已安全停止")
}
