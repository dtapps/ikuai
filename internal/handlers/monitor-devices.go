package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaiaccount"
	"ikuai/internal/ent/ikuaimonitorlanip"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// MonitorDevices 监控 - 终端监控
func MonitorDevices(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorDevicesRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 是否为HX请求
	isHXRequest := c.GetHeader("HX-Request") == "true"

	// 准备页面数据
	pageData := types.MonitorDevicesResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
			Total:    0,
		}, // 分页
		Accounts:         []*ent.IkuaiAccount{},          // 账号列表
		CurrentAccountID: requestParams.CurrentAccountID, // 当前选中的账号ID
		Devices:          []*ent.IkuaiMonitorLanip{},     // 监控中心 终端监控
	}

	// 查询账号列表或账号总数
	if !isHXRequest {
		allAccount, err := handlerDb.IkuaiAccount.Query().
			Order(ent.Asc(ikuaiaccount.FieldID)).
			All(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.Accounts = allAccount
		pageData.AccountCount = int64(len(allAccount))
	} else {
		accountCount, _ := handlerDb.IkuaiAccount.Query().
			Count(c)
		pageData.AccountCount = int64(accountCount)
	}

	// 监控中心 终端监控
	allDevice, err := handlerDb.IkuaiMonitorLanip.Query().
		WhereIf(requestParams.CurrentAccountID > 0, ikuaimonitorlanip.AccountIDEQ(requestParams.CurrentAccountID)).
		Order(ent.Desc(ikuaimonitorlanip.FieldTodayTotalAPIValue)).
		Paginate(c, requestParams.Page, requestParams.PageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range allDevice.Items {
		pageData.Devices = append(pageData.Devices, item)
	}

	// 分页信息
	pageData.Total = allDevice.Total

	// 渲染模板
	renderHTMLWithMenuAndHXRequest(
		c,
		filepath.Join("pages", "monitor-devices.html"),
		filepath.Join("fragments", "monitor-devices-table.html"),
		types.BasePageData[types.MonitorDevicesResponse]{
			Title: "终端监控",
			Data:  pageData,
		},
		"monitor-devices",
	)
}
