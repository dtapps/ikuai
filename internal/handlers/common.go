package handlers

import (
	"encoding/json"
	"ikuai/internal/types"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	MessageSuccess = "success"
)

// 通用渲染HTML
func renderHTML[T any](c *gin.Context, templateName string, data types.BasePageData[T]) {

	// 获取基础数据
	baseData := getBaseData[T](c)
	baseData.SetTitle(data.Title)
	baseData.SetData(data.Data)

	// 渲染HTML
	c.HTML(http.StatusOK, templateName, baseData)
}

// 通用渲染HTML和HX请求数据
func renderHTMLAndHXRequest[T any](c *gin.Context, pageTemplateName string, fragmentTemplateName string, data types.BasePageData[T]) {
	// 是否为HX请求
	isHXRequest := c.GetHeader("HX-Request") == "true"

	if !isHXRequest {
		// 获取基础数据
		baseData := getBaseData[T](c)
		baseData.SetTitle(data.Title)
		baseData.SetData(data.Data)

		// 渲染HTML
		c.HTML(http.StatusOK, pageTemplateName, baseData)
	} else {
		// 获取基础数据
		baseData := getBaseData[T](c)
		baseData.SetTitle(data.Title)
		baseData.SetData(data.Data)

		// 渲染HTML
		c.HTML(http.StatusOK, fragmentTemplateName, baseData)
	}
}

// 指定菜单渲染HTML
func renderHTMLWithMenu[T any](c *gin.Context, templateName string, data types.BasePageData[T], activeMenu string) {

	// 获取基础数据
	baseData := getBaseData[T](c)
	baseData.SetActiveMenu(activeMenu)
	baseData.SetTitle(data.Title)
	baseData.SetData(data.Data)

	// 渲染HTML
	c.HTML(http.StatusOK, templateName, baseData)
}

// 指定菜单渲染HTML和HX请求数据
func renderHTMLWithMenuAndHXRequest[T any](c *gin.Context, pageTemplateName string, fragmentTemplateName string, data types.BasePageData[T], activeMenu string) {
	// 是否为HX请求
	isHXRequest := c.GetHeader("HX-Request") == "true"

	if !isHXRequest {
		// 获取基础数据
		baseData := getBaseData[T](c)
		baseData.SetActiveMenu(activeMenu)
		baseData.SetTitle(data.Title)
		baseData.SetData(data.Data)

		// 渲染HTML
		c.HTML(http.StatusOK, pageTemplateName, baseData)
	} else {
		// 获取基础数据
		baseData := getBaseData[T](c)
		baseData.SetActiveMenu(activeMenu)
		baseData.SetTitle(data.Title)
		baseData.SetData(data.Data)

		// 渲染HTML
		c.HTML(http.StatusOK, fragmentTemplateName, baseData)
	}
}

// 获取基础数据
func getBaseData[T any](c *gin.Context) types.BasePageData[T] {
	// 构造 path + query
	currentPath := c.Request.URL.Path
	currentPathWithQuery := currentPath
	if q := c.Request.URL.RawQuery; q != "" {
		currentPathWithQuery += "?" + q
	}

	return types.BasePageData[T]{
		Context:              c,
		ActiveMenu:           getActiveMenu(c),
		CurrentPath:          currentPath,
		CurrentPathWithQuery: currentPathWithQuery,
	}
}

// 获取激活菜单
func getActiveMenu(c *gin.Context) string {
	// 先看是否手动设置了
	if menu, exists := c.Get("activeMenu"); exists {
		return menu.(string)
	}
	// 根据路径自动判断
	return getMenuByPath(c.Request.URL.Path)
}

// 根据路径获取菜单
func getMenuByPath(path string) string {
	if path == "/" || path == "/dashboard" {
		return "dashboard"
	}
	// 去掉开头的斜杠，用于匹配路由
	if newPath := strings.TrimPrefix(path, "/"); newPath != "" {
		return newPath
	}
	return ""
}

// TriggerHTMX 发送自定义事件到前端
func TriggerHTMX(c *gin.Context, eventName string, detail any) {
	payload := map[string]any{
		eventName: detail,
	}
	jsonBytes, _ := json.Marshal(payload)
	c.Header("HX-Trigger", string(jsonBytes))
}
