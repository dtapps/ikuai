package types

import (
	"log/slog"
	"net/url"
	"strings"
)

// UnescapeIfNeeded 如果字符串包含 URL 编码(%XX) 则尝试解码，否则直接返回原字符串
// 适用于 ent 字段预处理：先判空 -> 再判断是否需要解码 -> 不需要则返回原值 -> 需要则解码
func UnescapeIfNeeded(s string) string {
	// 1. 先判断入参有没有字符串（空值直接返回，符合 ent 默认值处理习惯）
	if len(s) == 0 {
		return s
	}

	// 2. 判断需不需要解码：不包含 % 符号则说明没有编码内容，直接返回原来的
	if !strings.Contains(s, "%") {
		return s
	}

	// 3. 需要解码：使用 QueryUnescape 处理 %20 这类编码
	//    如果确定是 Path 部分而非 Query，可改用 url.PathUnescape
	decoded, err := url.QueryUnescape(s)
	if err != nil {
		slog.Error("UnescapeIfNeeded", "err", err, "s", s)
		return ""
	}

	// 4. 解码成功，返回结果
	return decoded
}
