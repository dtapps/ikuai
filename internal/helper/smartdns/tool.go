package smartdns

import (
	"crypto/md5"
	"encoding/hex"
	"net/url"
)

// md5String 计算字符串的 MD5 值
func md5String(v string) string {
	d := []byte(v)
	m := md5.New()
	m.Write(d)
	return hex.EncodeToString(m.Sum(nil))
}

// mustParseURL 辅助函数（避免重复代码）
func mustParseURL(s string) *url.URL {
	u, _ := url.Parse(s)
	return u
}
