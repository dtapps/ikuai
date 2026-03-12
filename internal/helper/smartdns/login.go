package smartdns

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/cookiejar"

	"golang.org/x/net/publicsuffix"
)

// 登录请求结构
type LoginRequest struct {
	Password string `json:"password"`
	Username string `json:"username"`
}

// 登录响应结构
type LoginResponse struct {
	ExpiresIn string `json:"expires_in"`
	Token     string `json:"token"`
	TokenType string `json:"token_type"`
}

// 登录方法
func (c *SmartDNSClient) Login(ctx context.Context) error {
	c.loginMu.Lock()
	defer c.loginMu.Unlock()

	// 尝试恢复缓存的 Cookie
	if c.loadCookies() {
		// 验证会话是否还有效
		ok, err := c.checkLoginStatus(ctx)
		if ok {
			c.logger.InfoContext(ctx, "使用缓存会话登录",
				slog.String("username", c.Username),
				slog.Any("err", err),
			)
			return nil
		}
		c.logger.WarnContext(ctx, "缓存会话已过期，清理旧 Cookie 并重新登录...")
		c.jar, _ = cookiejar.New(&cookiejar.Options{
			PublicSuffixList: publicsuffix.List,
		})
		c.Client.SetCookieJar(c.jar)
	}

	result := &LoginResponse{}

	// 登录请求
	_, err := c.R().
		SetBody(LoginRequest{
			Password: c.Password,
			Username: c.Username,
		}).
		SetResult(result).
		Post("api/auth/login")
	if err != nil {
		c.logger.Error("请求失败",
			slog.Any("err", err),
		)
		return fmt.Errorf("login request failed: %v", err)
	}

	if result.Token == "" {
		c.logger.Error("登录失败",
			slog.Any("err", err),
		)
		return fmt.Errorf("login failed: token is empty")
	}

	// 登录成功 → 保存 Cookie 缓存
	_ = c.saveCookies()
	fmt.Println("✅ 登录成功")

	return nil
}
