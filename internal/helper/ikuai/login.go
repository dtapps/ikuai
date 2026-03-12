package ikuai

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http/cookiejar"

	"golang.org/x/net/publicsuffix"
)

// 登录方法
func (c *IKuaiClient) Login(ctx context.Context) error {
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

	// 准备登录参数
	passwd := md5String(c.Password)
	pass := base64.StdEncoding.EncodeToString([]byte("salt_11" + c.Password))

	result := &APIResponse{}

	// 登录请求
	_, err := c.R().
		SetBody(LoginRequest{
			Username: c.Username,
			Passwd:   passwd,
			Pass:     pass,
		}).
		SetResult(result).
		Post("Action/login")
	if err != nil {
		c.logger.Error("请求失败",
			slog.Any("err", err),
		)
		return fmt.Errorf("login request failed: %v", err)
	}

	if result.Code != 0 {
		c.logger.Error("登录失败",
			slog.Any("err", err),
		)
		return fmt.Errorf("login failed: code=%d, msg=%s", result.Code, result.Msg)
	}

	// 登录成功 → 保存 Cookie 缓存
	_ = c.saveCookies()
	fmt.Println("✅ 登录成功")

	return nil
}
