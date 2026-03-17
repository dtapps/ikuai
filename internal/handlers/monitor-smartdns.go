package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/smartdnsaccount"
	"ikuai/internal/ent/smartdnsdnsquery"
	"ikuai/internal/global"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

// MonitorSmartDNS 监控 - SmartDNS DNS 审计
func MonitorSmartDNS(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorSmartDNSRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 准备页面数据
	pageData := types.MonitorSmartDNSResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{}, // 分页
		UpdateTime:         time.Time{},                          // 更新时间
		Accounts:           []*ent.SmartDnsAccount{},             // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID,       // 当前选中的账号ID
		Queries:            []*ent.SmartDnsDnsQuery{},            // SmartDNS DNS查询次数
	}

	var err error

	// 查询账号列表
	pageData.Accounts, err = global.GvaEntDb.SmartDnsAccount.Query().
		Order(ent.Asc(smartdnsaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// SmartDNS DNS查询次数
	allQuerie, err := global.GvaEntDb.SmartDnsDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, smartdnsdnsquery.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(smartdnsdnsquery.FieldDate)).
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
	firstLastDate, err := global.GvaEntDb.SmartDnsDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, smartdnsdnsquery.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(smartdnsdnsquery.FieldUpdatedAt)).
		Select(smartdnsdnsquery.FieldUpdatedAt).
		First(c)
	if err == nil {
		pageData.UpdateTime = firstLastDate.UpdatedAt
	}

	// 渲染模板
	renderHTMLWithMenu(
		c,
		filepath.Join("pages", "monitor-smartdns.html"),
		types.BasePageData[types.MonitorSmartDNSResponse]{
			Title: "SmartDNS DNS 审计",
			Data:  pageData,
		},
		"monitor-smartdns",
	)
}
