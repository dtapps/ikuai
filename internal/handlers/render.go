package handlers

import (
	"crypto/md5" //nolint:gosec // MD5 仅用于生成缓存指纹，非安全用途
	"encoding/json"
	"fmt"
	"html/template"
	"ikuai/internal/global"
	"ikuai/internal/types"
	"io/fs"
	"log/slog"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// 渲染HTML模板
func renderTemplate[T any](c *gin.Context, pagePath string, data types.BasePageData[T]) {

	// 获取基础数据
	baseData := getBaseData[T](c)
	baseData.SetActiveMenu(data.ActiveMenu)
	baseData.SetTitle(data.Title)
	baseData.SetData(data.Data)

	// 检查是否是 HTMX 请求
	isHTMX := c.GetHeader("HX-Request") == "true"

	// 获取HX-If-Match头值
	ifMatch := c.GetHeader("HX-If-Match")

	// ETag 计算
	// 我们把影响 UI 的关键因素拼成一个唯一字符串
	// 只有当这些东西【全都不变】时，才返回 204
	var fingerprintSource = struct {
		ActiveMenu           string
		Title                string
		Data                 T
		CurrentPathWithQuery string
	}{
		ActiveMenu:           baseData.ActiveMenu,
		Title:                baseData.Title,
		Data:                 baseData.Data,
		CurrentPathWithQuery: baseData.CurrentPathWithQuery,
	}

	// 计算指纹
	h := md5.New() //nolint:gosec // MD5 仅用于生成缓存指纹，非安全用途
	if err := json.NewEncoder(h).Encode(fingerprintSource); err != nil {
		handlerLogger.ErrorContext(c, "[renderTemplate] 编码指纹失败", slog.Any("err", err))
	}
	fingerprint := fmt.Sprintf("%x", h.Sum(nil))

	handlerLogger.DebugContext(c, "[renderTemplate] 渲染模板",
		slog.String("pagePath", pagePath),
		slog.Bool("HX-Request", isHTMX),
		slog.String("HX-If-Match", ifMatch),
		slog.String("HX-Content-Sig", fingerprint),
	)

	// 只要数据没变、页码没变、路径没变，直接 204
	if isHTMX && ifMatch == fingerprint {
		c.Status(http.StatusNoContent)
		return
	}

	// 设置 HX-Content-Sig 响应头
	c.Header("HX-Content-Sig", fingerprint)

	// 显式声明，否则 JS 的 getResponseHeader 权限受限
	c.Header("Access-Control-Expose-Headers", "HX-Content-Sig, HX-Trigger")

	// 全局函数映射
	funcMap := handlerGinFuncMap

	// 获取资源文件系统
	efs := handlerEmbeddedFiles

	// 定义模板变量
	var tmpl *template.Template
	var err error

	// 判断是否为开发模式
	devMode := global.Version == "dev"
	if devMode {

		viewsDir := "cmd/backend/views"

		// 获取所有公共组件
		files, _ := filepath.Glob(filepath.Join(viewsDir, "components", "*.html"))

		// 加入基础布局
		files = append(files, filepath.Join(viewsDir, "layouts", "base.html"))

		// 自动加载【当前页面目录】下的所有 HTML
		pageDir := filepath.Dir(filepath.Join(viewsDir, pagePath))
		pageFiles, _ := filepath.Glob(filepath.Join(pageDir, "*.html"))
		files = append(files, pageFiles...)

		// 动态解析
		// ParseFiles 会处理同名 define，确保 pagePath 指定的文件具有最高优先级
		tmpl, err = template.New("base").Funcs(funcMap).ParseFiles(files...)
		if err != nil {
			c.String(http.StatusInternalServerError, "模板解析失败: %v", err)
			return
		}

	} else {

		viewsDir := "views"

		// 获取所有公共组件
		files, err := fs.Glob(efs, filepath.Join(viewsDir, "components", "*.html"))
		if err != nil {
			c.String(http.StatusInternalServerError, "获取公共组件失败:  %v", err)
			return
		}

		// 加入基础布局
		files = append(files, filepath.Join(viewsDir, "layouts", "base.html"))

		// 自动加载【当前页面目录】下的所有 HTML
		pageDir := filepath.Dir(filepath.Join(viewsDir, pagePath))
		pageFiles, err := fs.Glob(efs, filepath.Join(pageDir, "*.html"))
		if err != nil {
			c.String(http.StatusInternalServerError, "获取页面目录失败:  %v", err)
			return
		}
		files = append(files, pageFiles...)

		// 动态解析
		// ParseFiles 会处理同名 define，确保 pagePath 指定的文件具有最高优先级
		tmpl, err = template.New("base").Funcs(funcMap).ParseFS(efs, files...)
		if err != nil {
			c.String(http.StatusInternalServerError, "模板解析失败: %v", err)
			return
		}

	}

	// handlerLogger.DebugContext(c, "[renderTemplate] 渲染模板",
	// 	slog.String("pagePath", pagePath),
	// 	// slog.Any("data", data),
	// 	// slog.Any("baseData", baseData),
	// 	slog.Bool("devMode", devMode),
	// )

	if isHTMX {
		// 渲染 content 块
		c.Header("HX-Trigger", fmt.Sprintf(`{"updateMenu": "%s"}`, baseData.ActiveMenu))
		if err := tmpl.ExecuteTemplate(c.Writer, "content", baseData); err != nil {
			handlerLogger.ErrorContext(c, "[renderTemplate] 渲染 content 失败", slog.Any("err", err))
		}
	} else {
		// 渲染全部HTML
		if err := tmpl.ExecuteTemplate(c.Writer, "layouts/base.html", baseData); err != nil {
			handlerLogger.ErrorContext(c, "[renderTemplate] 渲染 base.html 失败", slog.Any("err", err))
		}
	}
}
