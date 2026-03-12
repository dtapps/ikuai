package ikuai

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
)

// cookieFile 返回多账号区分的缓存文件路径：./temp/session_{hash}.json
func (c *IKuaiClient) cookieFile(ctx context.Context) string {
	key := fmt.Sprintf("%s@%s", c.Username, c.BaseURL)
	// 取前 16 位，足够唯一
	hash := md5String(key)[:16]

	slog.DebugContext(ctx, "cookieFile 生成 Cookie 文件路径",
		slog.String("key", key),
		slog.String("hash", hash),
	)

	dir := filepath.Join(".", "temp")
	_ = os.MkdirAll(dir, 0755)
	return filepath.Join(dir, fmt.Sprintf("session_%s.json", hash))
}

// getCookies 获取当前 baseURL 对应的所有 Cookie
func (c *IKuaiClient) getCookies(ctx context.Context) []*http.Cookie {
	if c.jar == nil {
		return nil
	}
	return c.jar.Cookies(c.getCookieURL())
}

// setCookies 恢复 Cookie 到 Jar
func (c *IKuaiClient) setCookies(ctx context.Context, cookies []*http.Cookie) {
	if c.jar == nil {
		return
	}
	u := c.getCookieURL()
	for _, cookie := range cookies {
		c.jar.SetCookies(u, []*http.Cookie{cookie})
	}
}

// saveCookies 保存 CookieJar 到文件
func (c *IKuaiClient) saveCookies(ctx context.Context) error {
	cookies := c.getCookies(ctx)

	c.logger.DebugContext(ctx, "saveCookies 获取 Cookie",
		slog.Int("count", len(cookies)),
	)
	if len(cookies) == 0 {
		return nil // 无 Cookie 可保存
	}

	data, err := json.MarshalIndent(cookies, "", "  ")
	if err != nil {
		c.logger.DebugContext(ctx, "saveCookies 序列化 Cookie 失败",
			slog.Any("error", err),
		)
		return fmt.Errorf("marshal cookies failed: %v", err)
	}

	return os.WriteFile(c.cookieFile(ctx), data, 0644)
}

// loadCookies 从文件恢复 CookieJar
func (c *IKuaiClient) loadCookies(ctx context.Context) bool {
	data, err := os.ReadFile(c.cookieFile(ctx))
	if err != nil {
		c.logger.DebugContext(ctx, "loadCookies 获取 Cookie 文件失败",
			slog.Any("error", err),
		)
		return false
	}

	var cookies []*http.Cookie
	err = json.Unmarshal(data, &cookies)
	if err != nil {
		c.logger.DebugContext(ctx, "loadCookies 解析 Cookie 文件失败",
			slog.Any("error", err),
		)
		return false
	}

	c.setCookies(ctx, cookies)
	return true
}

// getCookieURL 返回用于操作 CookieJar 的 URL（确保路径匹配后端设置的 Path=/）
func (c *IKuaiClient) getCookieURL() *url.URL {
	u, _ := url.Parse(c.BaseURL)
	// 如果路径为空或是根路径，设置为 / 以匹配后端 Cookie 的 Path 属性
	if u.Path == "" || u.Path == "/" {
		u.Path = "/"
	}
	return u
}

// checkLoginStatus 轻量验证登录态
func (c *IKuaiClient) checkLoginStatus(ctx context.Context) (bool, error) {

	var result struct {
		Code int `json:"code"`
	}

	// 请求
	resp, err := c.R().
		SetBody(CommonRequest{
			Action:   "show",
			FuncName: "hardwareinfo",
			Param: map[string]any{
				"TYPE": "data",
			},
		}).
		SetResult(&result).
		SetContext(ctx).
		Post("Action/call")
	if err != nil {
		return false, err
	}

	c.logger.DebugContext(ctx, "checkLoginStatus 验证登录态",
		slog.Int("status_code", resp.StatusCode()),
		slog.Int("code", result.Code),
	)
	return resp.StatusCode() == http.StatusOK && result.Code == 0, nil
}
