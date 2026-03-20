package gin_server

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"ikuai/internal/helper/sys_env"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/dustin/go-humanize"
	"github.com/gin-contrib/multitemplate"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/tidwall/gjson"
)

type EnumDefinition struct {
	Values       []string
	Descriptions map[string]string // Value -> Label
}

var EnumRegistry = map[string]EnumDefinition{
	// CDN记录 记录类型
	// "cdn_type": {
	// 	Values:       schematype.GetCDNRecordTypes,
	// 	Descriptions: schematype.GetCDNRecordTypeDescriptions,
	// },
}

// 将原 main.go 的 funcMap 逻辑移入此处
func (m *GinServerManager) getTemplateFuncMap(ctx context.Context) template.FuncMap {

	// EnumItem 表示单个枚举项
	type EnumItem struct {
		Label string
		Value string
	}

	return template.FuncMap{
		// 判断是否为调试模式
		"isDebug": func() bool {
			return sys_env.GvaEnv.DEBUG
		},
		// 获取 ESA 身份
		"getEsaIdentity": func(c *gin.Context) string {
			// 安全保护：防止 c 为 nil 导致崩溃
			if c == nil {
				return ""
			}

			// 获取 ENV 配置（如果没有配置身份标，说明不开启验证）
			identity := sys_env.GvaEnv.ESA_IDENTITY
			if identity == "" {
				return ""
			}

			// 检查长期信任 Cookie
			trusted, err := c.Cookie("site_trusted")
			if err != nil {
				m.logger.ErrorContext(c, "getEsaIdentity",
					slog.String("trusted", trusted),
					slog.Any("err", err),
				)
			}
			if err == nil && trusted == "ok" {
				return ""
			}

			// 以上都不满足，说明是新访客或已过期，返回 Identity 触发前端弹窗
			return identity
		},
		// 获取 ESA 场景ID
		"getEsaSceneId": func() string {
			return sys_env.GvaEnv.ESA_SCENE_ID
		},
		// 字符串去空格
		"trim": strings.TrimSpace,
		// 字符串转换为大写
		"upper": strings.ToUpper,
		// 字符串替换
		"replace": strings.Replace,
		// 字符串替换所有
		"replaceAll": strings.ReplaceAll,
		// JSON 人性化
		"jsonify": func(v any) template.HTML {
			jsonStr, err := json.Marshal(v)
			if err != nil {
				m.logger.ErrorContext(ctx, "[jsonify] 序列化 JSON 失败",
					slog.Any("err", err),
				)
				return template.HTML("—")
			}
			return template.HTML(strings.ReplaceAll(string(jsonStr), "\n", ""))
		},
		// 加法
		"add": func(a, b int64) int64 {
			return a + b
		},
		// 减法
		"sub": func(a, b int64) int64 {
			return a - b
		},
		// 乘法
		"mul": func(a, b int64) int64 {
			return a * b
		},
		// 除法
		"div": func(a, b int64) int64 {
			return a / b
		},
		// 除法
		"divToFloat64": func(a, b int64) float64 {
			return float64(a) / float64(b)
		},
		// 百分比计算：直接返回 0-100 的整数或浮点数
		"percent": func(current, max int64) float64 {
			if max == 0 {
				return 0
			}
			res := (float64(current) / float64(max)) * 100
			if res > 100 {
				return 100
			}
			return res
		},
		// 转换类型
		"toInt": func(i any) int {
			return cast.ToInt(i)
		},
		"toInt64": func(i any) int64 {
			return cast.ToInt64(i)
		},
		"toUint": func(i any) uint {
			return cast.ToUint(i)
		},
		"toUint64": func(i any) uint64 {
			return cast.ToUint64(i)
		},
		"toFloat64": func(i any) float64 {
			return cast.ToFloat64(i)
		},
		// switch / icons / button 组件
		"dict": func(values ...any) (map[string]any, error) {
			if len(values)%2 != 0 {
				err := fmt.Errorf("期望有偶数个参数")
				m.logger.ErrorContext(ctx, "[dict] 函数参数错误",
					slog.Any("err", err),
				)
				return nil, err
			}
			ma := make(map[string]any, len(values)/2)
			for i := 0; i < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					err := fmt.Errorf("键必须是字符串")
					m.logger.ErrorContext(ctx, "[dict] 函数参数错误",
						slog.Any("err", err),
					)
					return nil, err
				}
				ma[key] = values[i+1]
			}
			return ma, nil
		},
		// 获取字段的枚举项
		"fieldEnumMap": func(fieldType string) []EnumItem {
			def, exists := EnumRegistry[fieldType]
			if !exists {
				return nil // 或返回空 slice：return []EnumItem{}
			}
			enumItems := make([]EnumItem, 0, len(def.Values))
			for _, value := range def.Values {
				label := def.Descriptions[value]
				if label == "" {
					label = value // 容错：若无描述，用值本身当标签
				}
				enumItems = append(enumItems, EnumItem{
					Label: label,
					Value: value,
				})
			}
			return enumItems
		},
		// 获取字段的枚举项值
		"fieldEnumValues": func(fieldType string) []string {
			if def, ok := EnumRegistry[fieldType]; ok {
				// 返回副本
				values := make([]string, len(def.Values))
				copy(values, def.Values)
				return values
			}
			return []string{}
		},
		// 获取字段枚举值对应的中文标签
		"fieldEnumLabel": func(fieldType string, value any) string {
			valueStr := cast.ToString(value)
			if def, ok := EnumRegistry[fieldType]; ok {
				if label, exists := def.Descriptions[valueStr]; exists {
					return label
				}
			}
			// 如果没找到描述，返回原值
			return valueStr
		},
		// 将多个字符串参数拼接为一个字符串
		"join": func(s ...string) string {
			if len(s) == 0 {
				return ""
			}
			return strings.Join(s, "")
		},
		// 将字符串按指定分隔符分割为字符串切片
		"slice": func(s ...string) []string {
			if len(s) == 0 {
				return []string{}
			}
			return s
		},
		// 将字符串按指定分隔符分割为字符串切片
		"split": func(s, sep string) []string {
			if s == "" || sep == "" {
				return []string{}
			}
			return strings.Split(s, sep)
		},
		// 判断字符串是否包含指定子字符串
		"contains": func(s, substr string) bool {
			if s == "" || substr == "" {
				return false
			}
			return strings.Contains(s, substr)
		},
		// 判断字符串是否相等（不区分大小写）
		"equalFold": func(s, t string) bool {
			return strings.EqualFold(s, t)
		},
		// 从 JSON 中提取字段
		"jsonGet": func(data json.RawMessage, path string) any {
			result := gjson.GetBytes(data, path)
			if !result.Exists() {
				m.logger.DebugContext(ctx, "[jsonGet] 字段不存在",
					slog.String("path", path),
				)
				return nil
			}
			return result.Value()
		},
		// 将 JSON 转换为 map[string]any
		"jsonToMap": func(data json.RawMessage) map[string]any {
			var result map[string]any
			if err := json.Unmarshal(data, &result); err != nil {
				m.logger.ErrorContext(ctx, "[jsonToMap] 反序列化 JSON 失败",
					slog.Any("err", err),
				)
				return nil
			}
			return result
		},
		// 将 JSON 转换为 []map[string]any
		"jsonToSlice": func(data json.RawMessage) []map[string]any {
			var result []map[string]any
			if err := json.Unmarshal(data, &result); err != nil {
				m.logger.ErrorContext(ctx, "[jsonToSlice] 反序列化 JSON 失败",
					slog.Any("err", err),
				)
				return nil
			}
			return result
		},
		// 将任意类型转换为 JSON 字符串
		"marshalJSON": func(v any) string {
			if v == nil || v == "" {
				return ""
			}
			b, err := json.Marshal(v)
			if err != nil {
				m.logger.ErrorContext(ctx, "[marshalJSON] 序列化 JSON 失败",
					slog.Any("err", err),
				)
				return ""
			}
			return string(b)
		},
		// 解析 解析记录的 ttl
		"parseRecordTTL": func(ttlType string, ttlValue any) string {
			// 尝试将 ttlValue 转换为整数
			ttl := cast.ToInt(ttlValue)
			// 根据 ttlType 进行解析
			if ttlType == "cloudflare-zone-record" || ttlType == "esa-site-record" {
				if ttl == 1 {
					return "自动"
				}
				switch {
				case ttl < 60:
					return fmt.Sprintf("%d 秒", ttl)
				case ttl < 3600:
					return fmt.Sprintf("%d 分钟", ttl/60)
				case ttl < 86400:
					return fmt.Sprintf("%d 小时", ttl/3600)
				default:
					return fmt.Sprintf("%d 天", ttl/86400)
				}
			}
			return fmt.Sprintf("%v", ttlValue)
		},
		// 格式化字节为人类可读格式，如 "1.23 MB"
		"formatBytes": func(b int64) string {
			return humanize.Bytes(uint64(b))
		},
		// 格式化数字为人类可读格式，如 "1,234"
		"formatNumber": func(b int64) string {
			return humanize.Comma(b)
		},
		// 计算百分比并格式化为字符串
		"formatPercent": func(hit, total int64) string {
			if total <= 0 {
				return "0%"
			}
			percent := float64(hit) / float64(total) * 100
			// 保留一位小数
			return fmt.Sprintf("%.1f%%", percent)
		},
		"addAny": func(a, b any) any {
			return a.(int64) + b.(int64)
		},
		"formatTime": func(t time.Time) string {
			return t.Format("15:04:05")
		},
		"formatDate": func(t time.Time) string {
			return t.Format("2006-01-02")
		},
		// 格式化时间为字符串，若为空则返回 "—"
		"formatTimeOrNil": func(t time.Time) string {
			if t.IsZero() {
				return "—"
			}
			return t.Format(time.DateTime)
		},
		// 格式化时间为 "X 前" 格式，如 "2 小时前"
		"diffForHumans": func(t time.Time) string {
			if t.IsZero() {
				return "—"
			}
			return carbon.NewCarbon(t).DiffForHumans()
		},
	}
}

// InitResource 整合了原 main.go 的 web_resource 逻辑
func (m *GinServerManager) InitResource(ctx context.Context, embeddedFiles embed.FS) {
	funcMap := m.getTemplateFuncMap(ctx)

	// 判断是否为开发模式
	devMode := m.config.Version == "dev"
	if devMode {
		// 开发环境：读取本地磁盘
		m.engine.HTMLRender = m.loadTemplates(ctx, "cmd/backend/templates", funcMap)
		m.engine.StaticFS("/static", http.Dir("cmd/backend/static"))
	} else {
		// 生产环境：读取 embed.FS
		m.engine.HTMLRender = m.loadTemplatesFS(ctx, embeddedFiles, funcMap)
		staticFS, _ := fs.Sub(embeddedFiles, "static")
		m.engine.StaticFS("/static", http.FS(staticFS))
	}
}

// 开发环境
func (m *GinServerManager) loadTemplates(ctx context.Context, templatePath string, funcMap template.FuncMap) multitemplate.Renderer {

	r := multitemplate.NewRenderer()

	layout := filepath.Join(templatePath, "layout", "base.html")
	index := filepath.Join(templatePath, "pages", "index.html")
	m.logger.DebugContext(ctx, "开发环境",
		slog.String("layout", layout),
		slog.String("index", index),
	)

	// 所有业务页面
	pages, err := filepath.Glob(filepath.Join(templatePath, "pages", "*.html"))
	if err != nil {
		m.logger.ErrorContext(ctx, "开发环境",
			slog.Any("err", err),
		)
		panic(err)
	}

	// 所有组件（自动注入）
	components, err := filepath.Glob(filepath.Join(templatePath, "components", "*.html"))
	if err != nil {
		m.logger.ErrorContext(ctx, "开发环境",
			slog.Any("err", err),
		)
		panic(err)
	}
	for _, c := range components {
		name := filepath.Join("components", filepath.Base(c))
		m.logger.DebugContext(ctx, "开发环境",
			slog.String("components", name),
		)
	}

	// 检查文件是否存在
	var fileExists func(string) bool = func(path string) bool {
		_, err := os.Stat(path)
		if err != nil {
			m.logger.ErrorContext(ctx, "开发环境",
				slog.Any("err", err),
			)
		}
		return err == nil
	}

	for _, p := range pages {
		name := filepath.Join("pages", filepath.Base(p))
		m.logger.DebugContext(ctx, "开发环境",
			slog.String("pages", name),
		)

		var extras []string

		var baseName string
		if strings.HasSuffix(p, "_detail.html") {
			// 特殊情况：如 p = "index_detail.html" → baseName = "index"
			baseName = strings.TrimSuffix(p, "_detail.html")
		} else if strings.HasSuffix(p, "_history.html") {
			// 普通情况，如 p = "index_history.html" → baseName = "index"
			baseName = strings.TrimSuffix(p, "_history.html")
		} else {
			// 普通情况，如 p = "index.html" → baseName = "index"
			baseName = strings.TrimSuffix(p, ".html")
		}

		// 检查对应的 _form.html 和 _popup.html 和 _view.html 和 _filter.html
		if formFile := baseName + "_form.html"; fileExists(formFile) {
			extras = append(extras, formFile)
		}
		if popupFile := baseName + "_popup.html"; fileExists(popupFile) {
			extras = append(extras, popupFile)
		}
		if popupFile := baseName + "_view.html"; fileExists(popupFile) {
			extras = append(extras, popupFile)
		}
		if popupFile := baseName + "_filter.html"; fileExists(popupFile) {
			extras = append(extras, popupFile)
		}

		// 页面模板 = base + index + components + extras + page
		files := []string{layout, index}
		files = append(files, components...) // 注入全部组件
		files = append(files, extras...)     // 注入额外文件
		files = append(files, p)             // 当前页面
		m.logger.DebugContext(ctx, "开发环境",
			slog.String("page", strings.Join(files, " -> ")),
		)

		r.AddFromFilesFuncs(
			name,
			funcMap,
			files...,
		)
	}

	return r
}

// 生产环境
func (m *GinServerManager) loadTemplatesFS(ctx context.Context, efs embed.FS, funcMap template.FuncMap) multitemplate.Renderer {

	r := multitemplate.NewRenderer()

	templatePath := "templates"

	layout := filepath.Join(templatePath, "layout", "base.html")
	index := filepath.Join(templatePath, "pages", "index.html")
	m.logger.DebugContext(ctx, "生产环境",
		slog.String("layout", layout),
		slog.String("index", index),
	)

	// 所有业务页面
	pages, err := fs.Glob(efs, filepath.Join(templatePath, "pages", "*.html"))
	if err != nil {
		m.logger.ErrorContext(ctx, "生产环境",
			slog.Any("err", err),
		)
		panic(err)
	}

	// 所有组件（自动注入）
	components, err := fs.Glob(efs, filepath.Join(templatePath, "components", "*.html"))
	if err != nil {
		m.logger.ErrorContext(ctx, "生产环境",
			slog.Any("err", err),
		)
		panic(err)
	}
	for _, c := range components {
		name := filepath.Join("components", filepath.Base(c))
		m.logger.DebugContext(ctx, "生产环境",
			slog.String("components", name),
		)
	}

	// 检查文件是否存在
	var fileExists func(string) bool = func(path string) bool {
		_, err := efs.Open(path)
		if err != nil {
			m.logger.ErrorContext(ctx, "生产环境",
				slog.Any("err", err),
			)
		}
		return err == nil
	}

	for _, p := range pages {
		name := filepath.Join("pages", filepath.Base(p))
		m.logger.DebugContext(ctx, "生产环境",
			slog.String("pages", name),
		)

		var extras []string

		var baseName string
		if strings.HasSuffix(p, "_detail.html") {
			// 特殊情况：如 p = "index_detail.html" → baseName = "index"
			baseName = strings.TrimSuffix(p, "_detail.html")
		} else if strings.HasSuffix(p, "_history.html") {
			// 普通情况，如 p = "index_history.html" → baseName = "index"
			baseName = strings.TrimSuffix(p, "_history.html")
		} else {
			// 普通情况，如 p = "index.html" → baseName = "index"
			baseName = strings.TrimSuffix(p, ".html")
		}

		// 检查对应的 _form.html 和 _popup.html 和 _view.html 和 _filter.html
		if formFile := baseName + "_form.html"; fileExists(formFile) {
			extras = append(extras, formFile)
		}
		if popupFile := baseName + "_popup.html"; fileExists(popupFile) {
			extras = append(extras, popupFile)
		}
		if popupFile := baseName + "_view.html"; fileExists(popupFile) {
			extras = append(extras, popupFile)
		}
		if popupFile := baseName + "_filter.html"; fileExists(popupFile) {
			extras = append(extras, popupFile)
		}

		// 页面模板 = base + index + components + extras + page
		files := []string{layout, index}
		files = append(files, components...) // 注入全部组件
		files = append(files, extras...)     // 注入额外文件

		files = append(files, p) // 当前页面
		m.logger.DebugContext(ctx, "生产环境",
			slog.String("page", strings.Join(files, " -> ")),
		)

		r.AddFromFSFuncs(
			name,
			funcMap,
			efs,
			files...,
		)
	}

	return r
}
