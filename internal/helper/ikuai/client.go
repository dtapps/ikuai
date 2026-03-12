package ikuai

import (
	"context"
	"encoding/json"
	"fmt"
	"ikuai/internal/helper/sys_env"
	"log/slog"
	"net/http/cookiejar"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"
	"resty.dev/v3"
)

// 登录请求结构
type LoginRequest struct {
	Username string `json:"username"`
	Passwd   string `json:"passwd"`
	Pass     string `json:"pass"`
}

// 通用请求
type CommonRequest struct {
	Action   string         `json:"action"`
	FuncName string         `json:"func_name"`
	Param    map[string]any `json:"param"`
}

// 通用响应
type APIResponse struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Results json.RawMessage `json:"results"`
}

// 将 Results 解析到目标结构体
func (r *APIResponse) UnmarshalResults(v any) error {
	if r.Results == nil || len(r.Results) == 0 {
		return nil
	}
	return json.Unmarshal(r.Results, v)
}

// 爱快客户端
type IKuaiClient struct {
	*resty.Client
	BaseURL  string
	Username string
	Password string
	jar      *cookiejar.Jar
	logger   *slog.Logger
	loginMu  sync.Mutex
}

// NewIKuaiClient 创建一个新的 爱快 客户端
func NewIKuaiClient(ctx context.Context, baseURL string, username string, password string) (*IKuaiClient, error) {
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

	return &IKuaiClient{
		Client:   client,
		BaseURL:  baseURL,
		Username: username,
		Password: password,
		jar:      jar,
		logger: slog.With(
			"component", "IKuai",
			"baseURL", baseURL,
			"username", username,
		),
	}, nil
}

var (
	clientPool sync.Map // key: string (URL+User), value: *IKuaiClient
	poolMu     sync.Mutex
)

// GetOrCreateClient 保证同一个账号只返回同一个 Client 实例
func GetOrCreateClient(ctx context.Context, baseURL string, username string, password string) (*IKuaiClient, error) {
	key := fmt.Sprintf("%s|%s", baseURL, username)

	// 先尝试直接从池里读
	if val, ok := clientPool.Load(key); ok {
		return val.(*IKuaiClient), nil
	}

	// 加锁创建
	poolMu.Lock()
	defer poolMu.Unlock()

	// 二次检查，防止并发进入
	if val, ok := clientPool.Load(key); ok {
		return val.(*IKuaiClient), nil
	}

	client, err := NewIKuaiClient(ctx, baseURL, username, password)
	if err != nil {
		return nil, err
	}

	clientPool.Store(key, client)
	return client, nil
}
