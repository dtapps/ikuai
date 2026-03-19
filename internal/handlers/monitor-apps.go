package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaiaccount"
	"ikuai/internal/ent/ikuaimonitorappflowproto3list"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

// MonitorApps 应用流量监控页面
func MonitorApps(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorAppsRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 准备页面数据
	pageData := types.MonitorAppsResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
			Total:    0,
		}, // 分页
		UpdateTime:       time.Time{},                            // 更新时间
		Accounts:         []*ent.IkuaiAccount{},                  // 账号列表
		CurrentAccountID: requestParams.CurrentAccountID,         // 当前选中的账号ID
		Apps:             []*ent.IkuaiMonitorAppFlowProto3List{}, // 应用流量列表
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

	// 查询应用流量列表，按 当前总计 倒序
	allApps, err := handlerDb.IkuaiMonitorAppFlowProto3List.Query().
		WhereIf(requestParams.CurrentAccountID > 0, ikuaimonitorappflowproto3list.AccountIDEQ(requestParams.CurrentAccountID)).
		Order(ent.Desc(ikuaimonitorappflowproto3list.FieldTotalAPIValue)).
		Paginate(c, requestParams.Page, requestParams.PageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range allApps.Items {
		pageData.Apps = append(pageData.Apps, item)
	}

	// 分页信息
	pageData.Total = allApps.Total

	// 查询出最新更新时间
	firstLastDate, err := handlerDb.IkuaiMonitorAppFlowProto3List.Query().
		WhereIf(requestParams.CurrentAccountID > 0, ikuaimonitorappflowproto3list.AccountIDEQ(requestParams.CurrentAccountID)).
		Order(ent.Desc(ikuaimonitorappflowproto3list.FieldUpdatedAt)).
		Select(ikuaimonitorappflowproto3list.FieldUpdatedAt).
		First(c)
	if err == nil {
		pageData.UpdateTime = firstLastDate.UpdatedAt
	}

	// 渲染模板
	renderHTMLWithMenu(
		c,
		filepath.Join("pages", "monitor-apps.html"),
		types.BasePageData[types.MonitorAppsResponse]{
			Title: "应用流量监控",
			Data:  pageData,
		},
		"monitor-apps",
	)
}
