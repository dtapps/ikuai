package gin_server

import (
	"fmt"
	"ikuai/internal/gin_middleware"
	"ikuai/internal/handlers"
	"log/slog"
	"net/http"
	"strings"
	"time"

	cache "github.com/chenyahui/gin-cache"
	"github.com/chenyahui/gin-cache/persist"
	"github.com/gin-gonic/gin"
)

// InitRoutes 聚合所有路由注册
func (m *GinServerManager) InitRoutes() {
	m.setupWebRouter()
	m.setupRespRouter()
}

// setupWebRouter 配置 Web 路由
func (m *GinServerManager) setupWebRouter() {
	r := m.engine

	// 内容类型中间件：根据路径设置响应 Content-Type
	r.Use(gin_middleware.ContentTypeMiddleware(m.logger))

	// 验证码
	r.POST("/captcha", handlers.Captcha)
	r.POST("/captcha/verify", handlers.Verify)

	// 根路径 - 提供HTML页面并渲染数据
	r.GET("/", handlers.MonitorApps)
	r.GET("/dashboard", handlers.MonitorApps)
	r.GET("/monitor/apps", handlers.MonitorApps)

	// 系统 DNS 审计
	r.GET("/monitor/dns", handlers.MonitorDNS)

	// 监控 - 终端监控
	r.GET("/monitor/devices", handlers.MonitorDevices)

	// 系统负载监控
	r.GET("/monitor/load", handlers.MonitorLoad)

	// SmartDNS DNS 审计
	r.GET("/monitor/smartdns", handlers.MonitorSmartDNS)

	// SmartDNS 深度分析
	r.GET("/monitor/smartdns/analysis", handlers.MonitorSmartDNSAnalysis)

	// AdGuardHome DNS 审计
	r.GET("/monitor/adguardhome", handlers.MonitorAdGuardHome)

	// AdGuardHome 深度分析
	r.GET("/monitor/adguardhome/analysis", handlers.MonitorAdGuardHomeAnalysis)

	// 任务信息
	r.GET("/task-info/:name", handlers.TaskInfo)

	// 账号管理
	r.GET("/account", handlers.AccountPage)
	r.POST("/account/:service/add", handlers.AccountAdd)
	r.POST("/account/:service/update", handlers.AccountUpdate)
	r.DELETE("/account/:service/:id", handlers.AccountDelete)
}

// setupRespRouter 配置响应路由
func (m *GinServerManager) setupRespRouter() {
	r := m.engine

	memoryStore := persist.NewMemoryStore(1 * time.Hour)

	const defaultIconSVG = `<svg xmlns='http://www.w3.org/2000/svg' width='36' height='36' viewBox='0 0 36 36'><g fill='none'><path fill='#39f' d='M15.6 10.8v4.8h-4.8c-.66 0-1.2-.54-1.2-1.2v-3.6c0-.66.54-1.2 1.2-1.2h3.6c.66 0 1.2.54 1.2 1.2'/><path fill='#4794eb' d='M25.2 9.6h-3.6c-.66 0-1.2.54-1.2 1.2v4.8h4.8c.66 0 1.2-.54 1.2-1.2v-3.6c0-.66-.54-1.2-1.2-1.2m0 10.8h-4.8v4.8c0 .66.54 1.2 1.2 1.2h3.6c.66 0 1.2-.54 1.2-1.2v-3.6c0-.66-.54-1.2-1.2-1.2m0-10.8h-3.6c-.66 0-1.2.54-1.2 1.2v4.8h4.8c.66 0 1.2-.54 1.2-1.2v-3.6c0-.66-.54-1.2-1.2-1.2m0 10.8h-4.8v4.8c0 .66.54 1.2 1.2 1.2h3.6c.66 0 1.2-.54 1.2-1.2v-3.6c0-.66-.54-1.2-1.2-1.2M26.4 0H9.6C4.32 0 0 4.32 0 9.6v16.8C0 31.68 4.32 36 9.6 36h16.8c5.28 0 9.6-4.32 9.6-9.6V9.6C36 4.32 31.68 0 26.4 0m-9.6 25.2c0 1.32-1.08 2.4-2.4 2.4h-3.6c-1.32 0-2.4-1.08-2.4-2.4v-3.6c0-1.32 1.08-2.4 2.4-2.4h6zm0-8.4h-6c-1.32 0-2.4-1.08-2.4-2.4v-3.6c0-1.32 1.08-2.4 2.4-2.4h3.6c1.32 0 2.4 1.08 2.4 2.4zm10.8 8.4c0 1.32-1.08 2.4-2.4 2.4h-3.6c-1.32 0-2.4-1.08-2.4-2.4v-6h6c1.32 0 2.4 1.08 2.4 2.4zm0-10.8c0 1.32-1.08 2.4-2.4 2.4h-6v-6c0-1.32 1.08-2.4 2.4-2.4h3.6c1.32 0 2.4 1.08 2.4 2.4zm-2.4 6h-4.8v4.8c0 .66.54 1.2 1.2 1.2h3.6c.66 0 1.2-.54 1.2-1.2v-3.6c0-.66-.54-1.2-1.2-1.2m0-10.8h-3.6c-.66 0-1.2.54-1.2 1.2v4.8h4.8c.66 0 1.2-.54 1.2-1.2v-3.6c0-.66-.54-1.2-1.2-1.2m-15.6 12v3.6c0 .66.54 1.2 1.2 1.2h3.6c.66 0 1.2-.54 1.2-1.2v-4.8h-4.8c-.66 0-1.2.54-1.2 1.2m15.6-12h-3.6c-.66 0-1.2.54-1.2 1.2v4.8h4.8c.66 0 1.2-.54 1.2-1.2v-3.6c0-.66-.54-1.2-1.2-1.2m0 0h-3.6c-.66 0-1.2.54-1.2 1.2v4.8h4.8c.66 0 1.2-.54 1.2-1.2v-3.6c0-.66-.54-1.2-1.2-1.2'/></g></svg>`

	r.GET("/icons/:appid.png", cache.CacheByRequestURI(memoryStore, 1*time.Hour), func(c *gin.Context) {
		appidFull := c.Param("appid.png")
		appid := strings.TrimSuffix(appidFull, ".png")
		targetURL := fmt.Sprintf("https://cloud-statics-files.oss-cn-beijing.aliyuncs.com/images/protocols/v4/%s.png", appid)

		m.logger.DebugContext(c, "请求图标",
			slog.String("appidFull", appidFull),
			slog.String("appid", appid),
			slog.String("targetURL", targetURL),
		)

		// 创建 Request 对象
		req, _ := http.NewRequest("GET", targetURL, nil)

		// 模拟浏览器头部，防止 OSS 拦截
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

		// 创建带超时的客户端，防止 OSS 响应慢导致挂起
		client := &http.Client{
			Timeout: 5 * time.Second,
		}
		resp, err := client.Do(req)

		if err != nil || resp.StatusCode != http.StatusOK {
			m.logger.ErrorContext(c, "请求图标失败",
				slog.String("appidFull", appidFull),
				slog.String("appid", appid),
				slog.String("targetURL", targetURL),
				slog.Int("statusCode", resp.StatusCode),
				slog.Any("err", err),
			)

			c.Header("Content-Type", "image/svg+xml")
			c.Header("Cache-Control", "public, max-age=3600") // 错误情况也给 1 小时缓存
			c.String(http.StatusOK, defaultIconSVG)
			return
		}
		defer func() {
			if err := resp.Body.Close(); err != nil {
				slog.ErrorContext(c.Request.Context(), "关闭响应体失败", slog.Any("err", err))
			}
		}()

		// 成功则返回原图
		c.Header("Cache-Control", "public, max-age=86400") // 成功缓存 24 小时
		c.DataFromReader(http.StatusOK, resp.ContentLength, resp.Header.Get("Content-Type"), resp.Body, nil)
	})
}
