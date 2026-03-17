package adguardhome

import (
	"crypto/md5"
	"encoding/hex"
)

// md5String 计算字符串的 MD5 值
func md5String(v string) string {
	d := []byte(v)
	m := md5.New()
	m.Write(d)
	return hex.EncodeToString(m.Sum(nil))
}
