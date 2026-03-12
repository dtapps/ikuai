package smartdns

import (
	"context"
	"fmt"
	"ikuai/internal/helper/sys_env"
	"log/slog"
	"net/http/cookiejar"
	"time"

	"golang.org/x/net/publicsuffix"
	"resty.dev/v3"
)

// SmartDNS客户端
type SmartDNSClient struct {
	*resty.Client
	BaseURL  string
	Username string
	Password string
	jar      *cookiejar.Jar
	logger   *slog.Logger
}

// NewSmartDNSClient 创建一个新的 SmartDNS 客户端
func NewSmartDNSClient(ctx context.Context, baseURL string, username string, password string) (*SmartDNSClient, error) {
	// 创建带 CookieJar 的 resty 客户端
	jar, err := cookiejar.New(&cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	})
	if err != nil {
		return nil, err
	}

	client := resty.New().
		SetBaseURL(baseURL).
		SetCookieJar(jar).
		SetHeader("Content-Type", "application/json").
		SetTimeout(30 * time.Second).
		SetDebug(sys_env.GvaEnv.DEBUG)

	return &SmartDNSClient{
		Client:   client,
		BaseURL:  baseURL,
		Username: username,
		Password: password,
		jar:      jar,
		logger:   slog.With("component", "SmartDNS"),
	}, nil
}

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

	// 尝试恢复缓存的 Cookie
	if c.loadCookies() {
		// 验证会话是否还有效
		ok, err := c.checkLoginStatus()
		if ok {
			c.logger.Info("使用缓存会话登录",
				slog.String("username", c.Username),
				slog.Any("err", err),
			)
			return nil
		}
		c.logger.Warn("缓存会话已过期，清理旧 Cookie 并重新登录...")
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

// 每小时查询次数
type HourlyQueryCount struct {
	HourlyQueryCount []struct {
		Hour       string `json:"hour"`
		QueryCount int64  `json:"query_count"`
	} `json:"hourly_query_count"`
	QueryTimestamp int64 `json:"query_timestamp"`
}

// 每小时查询次数
// /dashboard
func (c *SmartDNSClient) GetHourlyQueryCount(ctx context.Context) (result *HourlyQueryCount, err error) {
	// 发送请求
	_, err = c.R().
		SetResult(&result).
		SetContext(ctx).
		Get("api/stats/hourly-query-count")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	return result, nil
}

// 每日查询次数
type DailyQueryCount struct {
	DailyQueryCount []struct {
		Day        string `json:"day"`
		QueryCount int64  `json:"query_count"`
	} `json:"daily_query_count"`
	QueryTimestamp int64 `json:"query_timestamp"`
}

// 每日查询次数
// /dashboard
func (c *SmartDNSClient) GetDailyQueryCount(ctx context.Context) (result *DailyQueryCount, err error) {
	// 发送请求
	_, err = c.R().
		SetResult(&result).
		SetContext(ctx).
		Get("api/stats/daily-query-count")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	return result, nil
}
