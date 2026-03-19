package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaiaccount"
	"ikuai/internal/ent/ikuaimonitorlanip"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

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

	// 准备页面数据
	pageData := types.MonitorDevicesResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
			Total:    0,
		}, // 分页
		UpdateTime:       time.Time{},                    // 更新时间
		Accounts:         []*ent.IkuaiAccount{},          // 账号列表
		CurrentAccountID: requestParams.CurrentAccountID, // 当前选中的账号ID
		Devices:          []*ent.IkuaiMonitorLanip{},     // 监控中心 终端监控
	}

	// 查询账号列表
	allAccount, err := handlerDb.IkuaiAccount.Query().
		Order(ent.Asc(ikuaiaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageData.Accounts = allAccount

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

	// 查询出最新更新时间
	firstLastDate, err := handlerDb.IkuaiMonitorLanip.Query().
		WhereIf(requestParams.CurrentAccountID > 0, ikuaimonitorlanip.AccountIDEQ(requestParams.CurrentAccountID)).
		Order(ent.Desc(ikuaimonitorlanip.FieldUpdatedAt)).
		Select(ikuaimonitorlanip.FieldUpdatedAt).
		First(c)
	if err == nil {
		pageData.UpdateTime = firstLastDate.UpdatedAt
	}

	// 渲染模板
	renderHTMLWithMenu(
		c,
		filepath.Join("pages", "monitor-devices.html"),
		types.BasePageData[types.MonitorDevicesResponse]{
			Title: "终端监控",
			Data:  pageData,
		},
		"monitor-devices",
	)
}
