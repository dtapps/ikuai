package adguardhome

import (
	"context"
	"fmt"
	"ikuai/internal/helper/sys_env"
	"log/slog"
	"net/http/cookiejar"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"
	"resty.dev/v3"
)

// AdGuard Home 客户端
type AdGuardHomeClient struct {
	*resty.Client
	BaseURL  string
	Username string
	Password string
	jar      *cookiejar.Jar
	logger   *slog.Logger
	loginMu  sync.Mutex

	version string
}

// NewAdGuardHomeClient 创建一个新的 AdGuardHome 客户端
func NewAdGuardHomeClient(ctx context.Context, baseURL string, username string, password string) (*AdGuardHomeClient, error) {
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

	return &AdGuardHomeClient{
		Client:   client,
		BaseURL:  baseURL,
		Username: username,
		Password: password,
		jar:      jar,
		logger: slog.With(
			"component", "AdGuardHome",
			"baseURL", baseURL,
			"username", username,
		),
	}, nil
}

var (
	clientPool sync.Map // key: string (URL+User), value: *AdGuardHomeClient
	poolMu     sync.Mutex
)

// GetOrCreateClient 保证同一个账号只返回同一个 Client 实例
func GetOrCreateClient(ctx context.Context, baseURL string, username string, password string) (*AdGuardHomeClient, error) {
	key := fmt.Sprintf("%s|%s", baseURL, username)

	// 先尝试直接从池里读
	if val, ok := clientPool.Load(key); ok {
		return val.(*AdGuardHomeClient), nil
	}

	// 加锁创建
	poolMu.Lock()
	defer poolMu.Unlock()

	// 二次检查，防止并发进入
	if val, ok := clientPool.Load(key); ok {
		return val.(*AdGuardHomeClient), nil
	}

	client, err := NewAdGuardHomeClient(ctx, baseURL, username, password)
	if err != nil {
		return nil, err
	}

	clientPool.Store(key, client)
	return client, nil
}

// GetVersion 获取版本号
func (c *AdGuardHomeClient) GetVersion() string {
	return c.version
}
