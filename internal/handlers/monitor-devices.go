package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/account"
	"ikuai/internal/ent/monitorlanip"
	"ikuai/internal/global"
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
		CommonPageResponse: types.CommonPageResponse[any, any]{}, // 分页
		UpdateTime:         time.Time{},                          // 更新时间
		Accounts:           []*ent.Account{},                     // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID,       // 当前选中的账号ID
		Devices:            []*ent.MonitorLanip{},                // 监控中心 终端监控
	}

	var err error

	// 查询账号列表
	pageData.Accounts, err = global.GvaEntDb.Account.Query().
		Order(ent.Asc(account.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 监控中心 终端监控
	allDevice, err := global.GvaEntDb.MonitorLanip.Query().
		WhereIf(requestParams.CurrentAccountID > 0, monitorlanip.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(monitorlanip.FieldTodayTotalAPIValue)).
		Paginate(c, requestParams.Page, requestParams.PageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range allDevice.Items {
		pageData.Devices = append(pageData.Devices, item)
	}

	// 分页信息
	pageData.Page = allDevice.Page
	pageData.PageSize = allDevice.Size
	pageData.Total = allDevice.Total

	// 查询出最新更新时间
	firstLastDate, err := global.GvaEntDb.MonitorLanip.Query().
		WhereIf(requestParams.CurrentAccountID > 0, monitorlanip.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(monitorlanip.FieldUpdatedAt)).
		Select(monitorlanip.FieldUpdatedAt).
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
