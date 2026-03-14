package gin_server

import (
	"ikuai/internal/handlers"
)

// InitRoutes 聚合所有路由注册
func (m *GinServerManager) InitRoutes() {
	m.setupWebRouter()
}

// setupWebRouter 配置 Web 路由
func (m *GinServerManager) setupWebRouter() {
	r := m.engine

	// 验证码
	r.POST("/captcha", handlers.Captcha)
	r.POST("/captcha/verify", handlers.Verify)

	// 根路径 - 提供HTML页面并渲染数据
	r.GET("/", handlers.MonitorApps)
	r.GET("/dashboard", handlers.MonitorApps)
	r.GET("/monitor/apps", handlers.MonitorApps)

	// 监控 - 爱快 DNS 审计
	r.GET("/monitor/dns", handlers.MonitorDNS)

	// 监控 - SmartDNS DNS 审计
	r.GET("/monitor/smartdns", handlers.MonitorSmartDNS)
}
