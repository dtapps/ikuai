package smartdns

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
)

// cookieFile 返回多账号区分的缓存文件路径：./temp/session_{hash}.json
func (c *SmartDNSClient) cookieFile() string {
	key := fmt.Sprintf("%s@%s", c.Username, c.BaseURL)
	hash := md5String(key)[:16] // 取前 16 位，足够唯一

	dir := filepath.Join(".", "temp")
	_ = os.MkdirAll(dir, 0755)
	return filepath.Join(dir, fmt.Sprintf("session_%s.json", hash))
}

// getCookies 获取当前 baseURL 对应的所有 Cookie
func (c *SmartDNSClient) getCookies() []*http.Cookie {
	if c.jar == nil {
		return nil
	}
	return c.jar.Cookies(c.getCookieURL())
}

// setCookies 恢复 Cookie 到 Jar
func (c *SmartDNSClient) setCookies(cookies []*http.Cookie) {
	if c.jar == nil {
		return
	}
	u := c.getCookieURL()
	for _, cookie := range cookies {
		c.jar.SetCookies(u, []*http.Cookie{cookie})
	}
}

// saveCookies 保存 CookieJar 到文件
func (c *SmartDNSClient) saveCookies() error {
	cookies := c.getCookies()
	fmt.Printf("🔍 saveCookies: 获取到 %d 个 Cookie\n", len(cookies))
	if len(cookies) == 0 {
		return nil // 无 Cookie 可保存
	}

	data, err := json.MarshalIndent(cookies, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal cookies failed: %v", err)
	}

	return os.WriteFile(c.cookieFile(), data, 0644)
}

// loadCookies 从文件恢复 CookieJar
func (c *SmartDNSClient) loadCookies() bool {
	data, err := os.ReadFile(c.cookieFile())
	if err != nil {
		return false
	}

	var cookies []*http.Cookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		fmt.Printf("⚠️ 解析 Cookie 文件失败: %v\n", err)
		return false
	}

	c.setCookies(cookies)
	return true
}

// getCookieURL 返回用于操作 CookieJar 的 URL（确保路径匹配后端设置的 Path=/api）
func (c *SmartDNSClient) getCookieURL() *url.URL {
	u := mustParseURL(c.BaseURL)
	// 如果路径为空或是根路径，设置为 /api 以匹配后端 Cookie 的 Path 属性
	if u.Path == "" || u.Path == "/" {
		u.Path = "/api"
	}
	return u
}

// checkLoginStatus 轻量验证登录态
func (c *SmartDNSClient) checkLoginStatus() (bool, error) {

	var result struct {
		Error    string `json:"error,omitempty"`
		LogLevel string `json:"log_level,omitempty"`
	}

	// 构造登录请求
	_, err := c.R().
		SetResult(&result).
		Get("api/log/level")
	if err != nil {
		return false, err
	}

	return result.Error == "", nil
}
