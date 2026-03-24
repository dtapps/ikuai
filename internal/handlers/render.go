package handlers

import (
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

func GetGinHTML[T any](b *types.BasePageData[T]) gin.H {
	return gin.H{
		"Context":              b.Context,
		"ActiveMenu":           b.ActiveMenu,
		"Title":                b.Title,
		"Data":                 b.Data,
		"CurrentPath":          b.CurrentPath,
		"CurrentPathWithQuery": b.CurrentPathWithQuery,
	}
}

// 渲染HTML模板
func renderTemplate[T any](c *gin.Context, pagePath string, data types.BasePageData[T]) {

	// 获取基础数据
	baseData := getBaseData[T](c)
	baseData.SetActiveMenu(data.ActiveMenu)
	baseData.SetTitle(data.Title)
	baseData.SetData(data.Data)

	// 检查是否是 HTMX 请求
	isHTMX := c.GetHeader("HX-Request") == "true"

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

	handlerLogger.Info("[renderTemplate] 渲染模板",
		slog.String("pagePath", pagePath),
		slog.Any("data", data),
		slog.Any("baseData", baseData),
	)

	if isHTMX {
		// 渲染 content 块
		c.Header("HX-Trigger", fmt.Sprintf(`{"updateMenu": "%s"}`, baseData.ActiveMenu))
		tmpl.ExecuteTemplate(c.Writer, "content", baseData)
	} else {
		// 渲染全部HTML
		tmpl.ExecuteTemplate(c.Writer, "layouts/base.html", baseData)
	}
}
