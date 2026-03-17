package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/account"
	"ikuai/internal/ent/monitorsystemconnnum"
	"ikuai/internal/ent/monitorsystemonterminal"
	"ikuai/internal/ent/monitorsystemratestat"
	"ikuai/internal/global"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

// MonitorLoad 监控 - 系统负载监控
func MonitorLoad(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorLoadRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 准备页面数据
	pageData := types.MonitorLoadResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{}, // 分页
		UpdateTime:         time.Time{},                          // 更新时间
		Accounts:           []*ent.Account{},                     // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID,       // 当前选中的账号ID
		ConnStats:          []*ent.MonitorSystemConnNum{},        // 监控中心 负载监控 网络连接数
		TerminalStats:      []*ent.MonitorSystemOnTerminal{},     // 监控中心 负载监控 在线终端
		RateStats:          []*ent.MonitorSystemRateStat{},       // 监控中心 负载监控 总转发包数/网络负载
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

	// 监控中心 负载监控 网络连接数
	allConnStats, err := global.GvaEntDb.MonitorSystemConnNum.Query().
		WhereIf(requestParams.CurrentAccountID > 0, monitorsystemconnnum.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(monitorsystemconnnum.FieldDate)).
		Paginate(c, requestParams.Page, requestParams.PageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range allConnStats.Items {
		pageData.ConnStats = append(pageData.ConnStats, item)
	}

	// 监控中心 负载监控 在线终端
	allTerminalStats, err := global.GvaEntDb.MonitorSystemOnTerminal.Query().
		WhereIf(requestParams.CurrentAccountID > 0, monitorsystemonterminal.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(monitorsystemonterminal.FieldDate)).
		Paginate(c, requestParams.Page, requestParams.PageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range allTerminalStats.Items {
		pageData.TerminalStats = append(pageData.TerminalStats, item)
	}

	// 监控中心 负载监控 网络连接数总转发包数/网络负载
	allRateStat, err := global.GvaEntDb.MonitorSystemRateStat.Query().
		WhereIf(requestParams.CurrentAccountID > 0, monitorsystemratestat.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(monitorsystemratestat.FieldDate)).
		Paginate(c, requestParams.Page, requestParams.PageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range allRateStat.Items {
		pageData.RateStats = append(pageData.RateStats, item)
	}

	// 分页信息
	pageData.Page = allRateStat.Page
	pageData.PageSize = allRateStat.Size
	pageData.Total = allRateStat.Total

	// 查询出最新更新时间
	firstLastDate, err := global.GvaEntDb.MonitorSystemRateStat.Query().
		WhereIf(requestParams.CurrentAccountID > 0, monitorsystemratestat.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(monitorsystemratestat.FieldUpdatedAt)).
		Select(monitorsystemratestat.FieldUpdatedAt).
		First(c)
	if err == nil {
		pageData.UpdateTime = firstLastDate.UpdatedAt
	}

	// 渲染模板
	renderHTMLWithMenu(
		c,
		filepath.Join("pages", "monitor-load.html"),
		types.BasePageData[types.MonitorLoadResponse]{
			Title: "系统负载监控",
			Data:  pageData,
		},
		"monitor-load",
	)
}
