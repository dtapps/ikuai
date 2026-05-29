package adguardhome

import (
	"crypto/md5" //nolint:gosec // MD5 仅用于生成标识符，非安全用途
	"encoding/hex"
)

// md5String 计算字符串的 MD5 值
func md5String(v string) string {
	d := []byte(v)
	m := md5.New() //nolint:gosec // MD5 仅用于生成标识符，非安全用途
	m.Write(d)
	return hex.EncodeToString(m.Sum(nil))
}
