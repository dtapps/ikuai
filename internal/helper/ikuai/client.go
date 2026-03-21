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

	"github.com/jellydator/ttlcache/v3"
	"golang.org/x/net/publicsuffix"
	"golang.org/x/sync/singleflight"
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

	// 协议映射缓存 (TTL 12小时)
	protocolCache *ttlcache.Cache[string, map[string]string]

	// 用于防止缓存击穿的 singleflight 组
	// key 是缓存的 key，value 是共享的结果
	sf singleflight.Group

	version string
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

	// 初始化 ttlcache
	cache := ttlcache.New(
		ttlcache.WithTTL[string, map[string]string](12*time.Hour),
		// 禁止在命中时刷新 TTL (我们希望固定 12 小时过期，而不是每次读取都续期)
		ttlcache.WithDisableTouchOnHit[string, map[string]string](),
	)

	iClient := &IKuaiClient{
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
		protocolCache: cache,
	}

	// 启动后台清理协程 (自动删除过期数据)
	go iClient.protocolCache.Start()

	return iClient, nil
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

// GetVersion 获取版本号
func (c *IKuaiClient) GetVersion() string {
	return c.version
}
