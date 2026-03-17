package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/adguardhomeaccount"
	"ikuai/internal/ent/adguardhomeclienttop"
	"ikuai/internal/ent/adguardhomednsquery"
	"ikuai/internal/ent/adguardhomedomaintop"
	"ikuai/internal/ent/smartdnsdnsquery"
	"ikuai/internal/global"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/gin-gonic/gin"
)

// MonitorAdGuardHome AdGuardHome DNS 审计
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
		DnsTotal:           &ent.AdGuardHomeDnsQuery{},           // AdGuardHome 累计DNS查询次数
		DnsToday:           &ent.AdGuardHomeDnsQuery{},           // AdGuardHome 今天DNS查询次数
		DnsDailyStats:      []*ent.AdGuardHomeDnsQuery{},         // AdGuardHome 每日DNS查询次数
	}

	// 查询账号列表
	allAccount, err := global.GvaEntDb.AdGuardHomeAccount.Query().
		Order(ent.Asc(adguardhomeaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageData.Accounts = allAccount

	// 是否需要聚合逻辑 (只有在未指定账号且存在多个账号时才需要 SUM)
	needAggregate := requestParams.CurrentAccountID == 0 && len(pageData.Accounts) > 1

	// AdGuardHome DNS查询次数
	var allAdGuardHomeDnsQuery []*ent.AdGuardHomeDnsQuery
	if !needAggregate {
		allQuerie, err := global.GvaEntDb.AdGuardHomeDnsQuery.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomednsquery.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomednsquery.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		allAdGuardHomeDnsQuery = allQuerie.Items

		// 分页信息
		pageData.Page = allQuerie.Page
		pageData.PageSize = allQuerie.Size
		pageData.Total = allQuerie.Total
	} else {
		// 获取总数
		dates, err := global.GvaEntDb.SmartDnsDnsQuery.Query().
			Unique(false).
			Select(smartdnsdnsquery.FieldDate).
			GroupBy(smartdnsdnsquery.FieldDate).
			Strings(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 查询当前页数据
		err = global.GvaEntDb.AdGuardHomeDnsQuery.Query().
			Order(ent.Desc(adguardhomednsquery.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					// sql.As(sql.Min(adguardhomednsquery.FieldCreatedAt), adguardhomednsquery.FieldCreatedAt),
					// sql.As(sql.Max(adguardhomednsquery.FieldUpdatedAt), adguardhomednsquery.FieldUpdatedAt),
					adguardhomednsquery.FieldID,
					adguardhomednsquery.FieldCreatedAt,
					adguardhomednsquery.FieldUpdatedAt,
					adguardhomednsquery.FieldDate,
					sql.As(sql.Sum(adguardhomednsquery.FieldCount), adguardhomednsquery.FieldCount),
					sql.As(sql.Sum(adguardhomednsquery.FieldCountAPIValue), adguardhomednsquery.FieldCountAPIValue),
					sql.As(sql.Sum(adguardhomednsquery.FieldCountDailyDelta), adguardhomednsquery.FieldCountDailyDelta),
				).GroupBy(adguardhomednsquery.FieldDate)
			}).
			Select().
			Scan(c, &allAdGuardHomeDnsQuery)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 分页信息
		pageData.Page = requestParams.Page
		pageData.PageSize = requestParams.PageSize
		pageData.Total = int64(len(dates))
	}

	pageData.DnsDailyStats = allAdGuardHomeDnsQuery

	// 网络配置 DNS服务 累计请求次数
	var totals []*ent.AdGuardHomeDnsQuery
	err = global.GvaEntDb.AdGuardHomeDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, adguardhomednsquery.AccountID(requestParams.CurrentAccountID)).
		Modify(func(s *sql.Selector) {
			s.Select(
				sql.As(sql.Sum(adguardhomednsquery.FieldCount), adguardhomednsquery.FieldCount),
				sql.As(sql.Sum(adguardhomednsquery.FieldCountAPIValue), adguardhomednsquery.FieldCountAPIValue),
				sql.As(sql.Sum(adguardhomednsquery.FieldCountDailyDelta), adguardhomednsquery.FieldCountDailyDelta),
			)
		}).
		Select().
		Scan(c, &totals)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	if len(totals) > 0 {
		pageData.DnsTotal = totals[0]
	}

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

// MonitorAdGuardHomeAnalysis AdGuardHome 深度分析
func MonitorAdGuardHomeAnalysis(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorAdGuardHomeAnalysisRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 准备页面数据
	pageData := types.MonitorAdGuardHomeAnalysisResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{}, // 分页
		UpdateTime:         time.Time{},                          // 更新时间
		Accounts:           []*ent.AdGuardHomeAccount{},          // 账号列表
		ActiveTab:          requestParams.ActiveTab,              // 当前选中的tab
		CurrentAccountID:   requestParams.CurrentAccountID,       // 当前选中的账号ID
		ClientTops:         []*ent.AdGuardHomeClientTop{},        // AdGuardHome 客户端Top
		DomainTops:         []*ent.AdGuardHomeDomainTop{},        // AdGuardHome 域名Top
	}

	// 查询账号列表
	allAccount, err := global.GvaEntDb.AdGuardHomeAccount.Query().
		Order(ent.Asc(adguardhomeaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageData.Accounts = allAccount

	if requestParams.ActiveTab == "client" {
		// AdGuardHome 客户端Top
		allClientTop, err := global.GvaEntDb.AdGuardHomeClientTop.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomeclienttop.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomeclienttop.FieldCountAPIValue)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		for _, item := range allClientTop.Items {
			pageData.ClientTops = append(pageData.ClientTops, item)
		}

		// 分页信息
		pageData.Page = allClientTop.Page
		pageData.PageSize = allClientTop.Size
		pageData.Total = allClientTop.Total

		// 查询出最新更新时间
		firstLastDate, err := global.GvaEntDb.AdGuardHomeClientTop.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomeclienttop.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomeclienttop.FieldUpdatedAt)).
			Select(adguardhomeclienttop.FieldUpdatedAt).
			First(c)
		if err == nil {
			pageData.UpdateTime = firstLastDate.UpdatedAt
		}

		// 查询出最大查询次数
		maxQueryCount, err := global.GvaEntDb.AdGuardHomeClientTop.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomeclienttop.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomeclienttop.FieldCount)).
			Select(adguardhomeclienttop.FieldCount).
			First(c)
		if err == nil {
			pageData.MaxCount = maxQueryCount.Count
		}

		// 查询出最大查询次数（API返回值）
		maxQueryCountApi, err := global.GvaEntDb.AdGuardHomeClientTop.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomeclienttop.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomeclienttop.FieldCountAPIValue)).
			Select(adguardhomeclienttop.FieldCountAPIValue).
			First(c)
		if err == nil {
			pageData.MaxCountAPIValue = maxQueryCountApi.CountAPIValue
		}
	}

	if requestParams.ActiveTab == "domain" {
		// AdGuardHome 域名Top
		allDomainTop, err := global.GvaEntDb.AdGuardHomeDomainTop.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomedomaintop.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomeclienttop.FieldCountAPIValue)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		for _, item := range allDomainTop.Items {
			pageData.DomainTops = append(pageData.DomainTops, item)
		}

		// 分页信息
		pageData.Page = allDomainTop.Page
		pageData.PageSize = allDomainTop.Size
		pageData.Total = allDomainTop.Total

		// 查询出最新更新时间
		firstLastDate, err := global.GvaEntDb.AdGuardHomeDomainTop.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomedomaintop.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomeclienttop.FieldUpdatedAt)).
			Select(adguardhomeclienttop.FieldUpdatedAt).
			First(c)
		if err == nil {
			pageData.UpdateTime = firstLastDate.UpdatedAt
		}

		// 查询出最大查询次数
		maxQueryCount, err := global.GvaEntDb.AdGuardHomeDomainTop.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomedomaintop.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomeclienttop.FieldCount)).
			Select(adguardhomeclienttop.FieldCount).
			First(c)
		if err == nil {
			pageData.MaxCount = maxQueryCount.Count
		}

		// 查询出最大查询次数（API返回值）
		maxQueryCountApi, err := global.GvaEntDb.AdGuardHomeDomainTop.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomedomaintop.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomedomaintop.FieldCountAPIValue)).
			Select(adguardhomedomaintop.FieldCountAPIValue).
			First(c)
		if err == nil {
			pageData.MaxCountAPIValue = maxQueryCountApi.CountAPIValue
		}
	}

	// 渲染模板
	renderHTMLWithMenu(
		c,
		filepath.Join("pages", "monitor-adguardhome-analysis.html"),
		types.BasePageData[types.MonitorAdGuardHomeAnalysisResponse]{
			Title: "AdGuardHome 深度分析",
			Data:  pageData,
		},
		"monitor-adguardhome-analysis",
	)
}
