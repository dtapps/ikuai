package adguardhome

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/cookiejar"

	"golang.org/x/net/publicsuffix"
)

// 登录请求结构
type LoginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

// 登录
func (c *AdGuardHomeClient) Login(ctx context.Context) error {
	c.loginMu.Lock()
	defer c.loginMu.Unlock()

	c.logger.DebugContext(ctx, "准备登录，获取 Cookie")

	for _, ck := range c.jar.Cookies(c.getCookieURL()) {
		c.logger.DebugContext(ctx, "实际存储的Cookie",
			slog.String("name", ck.Name),
			slog.String("path", ck.Path),
			slog.String("domain", ck.Domain),
		)
	}

	// 先检查内存中的 Jar 是否已经有有效的 Cookie
	if len(c.jar.Cookies(c.getCookieURL())) > 0 {
		ok, _ := c.checkLoginStatus(ctx)
		if ok {
			return nil
		}
	}

	// 只有内存里没有，才去尝试读磁盘
	if c.loadCookies(ctx) {
		// 验证会话是否还有效
		ok, _ := c.checkLoginStatus(ctx)
		if ok {
			return nil
		}
		c.logger.WarnContext(ctx, "缓存会话已过期，清理旧 Cookie 并重新登录...")
		c.jar, _ = cookiejar.New(&cookiejar.Options{
			PublicSuffixList: publicsuffix.List,
		})
		c.Client.SetCookieJar(c.jar)
	}

	// 登录请求
	resp, err := c.R().
		SetBody(LoginRequest{
			Name:     c.Username,
			Password: c.Password,
		}).
		Post("control/login")
	if err != nil {
		c.logger.ErrorContext(ctx, "请求失败",
			slog.Any("err", err),
		)
		return fmt.Errorf("login request failed: %v", err)
	}

	// 检查登录响应
	if resp.StatusCode() != http.StatusOK {
		c.logger.ErrorContext(ctx, "登录失败",
			slog.Int("status_code", resp.StatusCode()),
		)
		return fmt.Errorf("login failed: status code %d", resp.StatusCode())
	}

	// 登录成功 → 保存 Cookie 缓存
	_ = c.saveCookies(ctx)

	c.logger.InfoContext(ctx, "✅ 登录成功")

	return nil
}
