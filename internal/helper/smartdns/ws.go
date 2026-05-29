package smartdns

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type MetricsMessage struct {
	TotalQueryCount    int64   `json:"total_query_count,omitempty"`    // 总查询次数
	BlockQueryCount    int64   `json:"block_query_count,omitempty"`    // 被阻止的查询次数
	QPS                int64   `json:"qps,omitempty"`                  // 每秒查询次数
	CacheHitRate       float64 `json:"cache_hit_rate,omitempty"`       // 缓存命中率
	CacheNumber        int64   `json:"cache_number,omitempty"`         // 缓存数量
	CacheMemorySize    int64   `json:"cache_memory_size,omitempty"`    // 缓存内存大小
	AvgQueryTime       float64 `json:"avg_query_time,omitempty"`       // 平均查询时间
	FailQueryCount     int64   `json:"fail_query_count,omitempty"`     // 失败查询次数
	IsMetricsSuspended bool    `json:"is_metrics_suspended,omitempty"` // 是否挂起指标
	MemoryUsage        int64   `json:"memory_usage,omitempty"`         // 内存使用
	RequestDropCount   int64   `json:"request_drop_count,omitempty"`   // 请求丢弃次数
}

// FetchMetrics 单次连接获取指标数据（带 Cookie 认证）
func (c *SmartDNSClient) FetchMetrics(ctx context.Context, timeout time.Duration) (*MetricsMessage, error) {
	// 1. 解析 BaseURL
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base url failed: %w", err)
	}

	// 2. 确定协议
	scheme := "ws"
	isSecure := false
	if u.Scheme == "https" {
		scheme = "wss"
		isSecure = true
	}

	wsURL := fmt.Sprintf("%s://%s/api/stats/metrics", scheme, u.Host)

	// 3. 构造用于提取 Cookie 的 URL (关键：Domain 必须匹配)
	cookieURL := &url.URL{
		Scheme: u.Scheme,
		Host:   u.Host,
		Path:   "/api/stats/metrics",
	}

	// 4. 准备 Header 并注入 Cookie
	header := http.Header{
		// "Upgrade":    {"websocket"},
		// "Connection": {"Upgrade"},
		"Host":   {u.Host},
		"Origin": {c.BaseURL},
	}
	if c.jar != nil {
		cookies := c.jar.Cookies(cookieURL)
		c.logger.DebugContext(ctx, "Extracted cookies for WebSocket",
			"url", cookieURL.String(),
			"count", len(cookies),
			"cookies", cookies, // 打印具体 Cookie 内容以便调试
		)

		if len(cookies) > 0 {
			var cookieParts []string
			for _, cookie := range cookies {
				cookieParts = append(cookieParts, fmt.Sprintf("%s=%s", cookie.Name, cookie.Value))
			}
			header.Set("Cookie", strings.Join(cookieParts, "; "))
		} else {
			// ⚠️ 警告：如果没有 Cookie，大概率会认证失败
			c.logger.WarnContext(ctx, "No cookies found for domain, auth might fail", "domain", u.Host)
		}
	}

	// 5. 创建 Dialer (核心修复部分)
	dialer := websocket.Dialer{
		Proxy:            http.ProxyFromEnvironment,
		HandshakeTimeout: timeout,
	}

	if isSecure {
		// 提取主机名用于 SNI (Server Name Indication)
		hostName := u.Hostname()

		dialer.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true,     //nolint:gosec // 跳过证书验证 (适配自签名/内网证书)
			ServerName:         hostName, // ⭐ 关键：显式指定 SNI，否则某些服务端会拒绝
		}
		c.logger.DebugContext(ctx, "TLS Configured for WSS", "serverName", hostName)
	}

	// 6. 发起连接
	fetchCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, resp, err := dialer.DialContext(fetchCtx, wsURL, header)
	if err != nil {
		// 增强错误信息
		if resp != nil {
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			return nil, fmt.Errorf("websocket handshake failed: status=%d, body=%s, err=%w",
				resp.StatusCode, string(body), err)
		}
		return nil, fmt.Errorf("websocket dial failed: %w", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	// 7. 读取数据
	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return nil, fmt.Errorf("set read deadline failed: %w", err)
	}

	var msg MetricsMessage
	if err := conn.ReadJSON(&msg); err != nil {
		return nil, fmt.Errorf("read metrics failed: %w", err)
	}

	c.logger.InfoContext(ctx, "Successfully fetched metrics via WebSocket", "domain", u.Host)
	return &msg, nil
}
