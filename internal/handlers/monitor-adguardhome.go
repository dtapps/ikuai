package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/adguardhomeaccount"
	"ikuai/internal/ent/adguardhomednsquery"
	"ikuai/internal/global"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

// MonitorAdGuardHome 监控 - AdGuardHome DNS 审计
func MonitorAdGuardHome(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorAdGuardHomeRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 准备页面数据
	pageData := types.MonitorAdGuardHomeResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{}, // 分页
		UpdateTime:         time.Time{},                          // 更新时间
		Accounts:           []*ent.AdGuardHomeAccount{},          // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID,       // 当前选中的账号ID
		Queries:            []*ent.AdGuardHomeDnsQuery{},         // AdGuardHome DNS查询次数
	}

	var err error

	// 查询账号列表
	pageData.Accounts, err = global.GvaEntDb.AdGuardHomeAccount.Query().
		Order(ent.Asc(adguardhomeaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// AdGuardHome DNS查询次数
	allQuerie, err := global.GvaEntDb.AdGuardHomeDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, adguardhomednsquery.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(adguardhomednsquery.FieldDate)).
		Paginate(c, requestParams.Page, requestParams.PageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range allQuerie.Items {
		pageData.Queries = append(pageData.Queries, item)
	}

	// 分页信息
	pageData.Page = allQuerie.Page
	pageData.PageSize = allQuerie.Size
	pageData.Total = allQuerie.Total

	// 查询出最新更新时间
	firstLastDate, err := global.GvaEntDb.AdGuardHomeDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, adguardhomednsquery.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(adguardhomednsquery.FieldUpdatedAt)).
		Select(adguardhomednsquery.FieldUpdatedAt).
		First(c)
	if err == nil {
		pageData.UpdateTime = firstLastDate.UpdatedAt
	}

	// 渲染模板
	renderHTMLWithMenu(
		c,
		filepath.Join("pages", "monitor-adguardhome.html"),
		types.BasePageData[types.MonitorAdGuardHomeResponse]{
			Title: "AdGuardHome DNS 审计",
			Data:  pageData,
		},
		"monitor-adguardhome",
	)
}
