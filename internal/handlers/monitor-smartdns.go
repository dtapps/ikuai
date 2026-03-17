package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/smartdnsaccount"
	"ikuai/internal/ent/smartdnsclienttop"
	"ikuai/internal/ent/smartdnsdnsquery"
	"ikuai/internal/ent/smartdnsdomaintop"
	"ikuai/internal/global"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/gin-gonic/gin"
)

// MonitorSmartDNS SmartDNS DNS 审计
func MonitorSmartDNS(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorSmartDNSRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 准备页面数据
	pageData := types.MonitorSmartDNSResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
		}, // 分页
		UpdateTime:       time.Time{},                    // 更新时间
		Accounts:         []*ent.SmartDnsAccount{},       // 账号列表
		CurrentAccountID: requestParams.CurrentAccountID, // 当前选中的账号ID
		DnsTotal:         &ent.SmartDnsDnsQuery{},        // SmartDNS 累计DNS查询次数
		DnsToday:         &ent.SmartDnsDnsQuery{},        // SmartDNS 今天DNS查询次数
		DnsDailyStats:    []*ent.SmartDnsDnsQuery{},      // SmartDNS 每日DNS查询次数
	}

	// 查询账号列表
	allAccount, err := global.GvaEntDb.SmartDnsAccount.Query().
		Order(ent.Asc(smartdnsaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageData.Accounts = allAccount

	// 是否需要聚合逻辑 (只有在未指定账号且存在多个账号时才需要 SUM)
	needAggregate := requestParams.CurrentAccountID == 0 && len(pageData.Accounts) > 1

	// SmartDNS DNS查询次数
	if !needAggregate {
		allQuerie, err := global.GvaEntDb.SmartDnsDnsQuery.Query().
			WhereIf(requestParams.CurrentAccountID > 0, smartdnsdnsquery.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(smartdnsdnsquery.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DnsDailyStats = allQuerie.Items

		// 分页信息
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
		var allSmartDnsDnsQuery []*ent.SmartDnsDnsQuery
		err = global.GvaEntDb.SmartDnsDnsQuery.Query().
			Order(ent.Desc(smartdnsdnsquery.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					// sql.As(sql.Min(smartdnsdnsquery.FieldCreatedAt), smartdnsdnsquery.FieldCreatedAt),
					// sql.As(sql.Max(smartdnsdnsquery.FieldUpdatedAt), smartdnsdnsquery.FieldUpdatedAt),
					smartdnsdnsquery.FieldID,
					smartdnsdnsquery.FieldCreatedAt,
					smartdnsdnsquery.FieldUpdatedAt,
					smartdnsdnsquery.FieldDate,
					sql.As(sql.Sum(smartdnsdnsquery.FieldQueryCount), smartdnsdnsquery.FieldQueryCount),
					sql.As(sql.Sum(smartdnsdnsquery.FieldQueryCountAPIValue), smartdnsdnsquery.FieldQueryCountAPIValue),
					sql.As(sql.Sum(smartdnsdnsquery.FieldQueryCountDailyDelta), smartdnsdnsquery.FieldQueryCountDailyDelta),
				).
					GroupBy(smartdnsdnsquery.FieldDate)
			}).
			Select().
			Scan(c, &allSmartDnsDnsQuery)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DnsDailyStats = allSmartDnsDnsQuery

		// 分页信息
		pageData.Total = int64(len(dates))
	}

	// 网络配置 DNS服务 累计请求次数
	var totals []*ent.SmartDnsDnsQuery
	err = global.GvaEntDb.SmartDnsDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, smartdnsdnsquery.AccountIDEQ(requestParams.CurrentAccountID)).
		Modify(func(s *sql.Selector) {
			s.Select(
				sql.As(sql.Sum(smartdnsdnsquery.FieldQueryCount), smartdnsdnsquery.FieldQueryCount),
				sql.As(sql.Sum(smartdnsdnsquery.FieldQueryCountAPIValue), smartdnsdnsquery.FieldQueryCountAPIValue),
				sql.As(sql.Sum(smartdnsdnsquery.FieldQueryCountDailyDelta), smartdnsdnsquery.FieldQueryCountDailyDelta),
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
	firstLastDate, err := global.GvaEntDb.SmartDnsDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, smartdnsdnsquery.AccountIDEQ(requestParams.CurrentAccountID)).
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

// MonitorSmartDNSAnalysis SmartDNS 深度分析
func MonitorSmartDNSAnalysis(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorSmartDNSAnalysisRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 准备页面数据
	pageData := types.MonitorSmartDNSAnalysisResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
		}, // 分页
		UpdateTime:       time.Time{},                    // 更新时间
		Accounts:         []*ent.SmartDnsAccount{},       // 账号列表
		ActiveTab:        requestParams.ActiveTab,        // 当前选中的tab
		CurrentAccountID: requestParams.CurrentAccountID, // 当前选中的账号ID
		ClientTops:       []*ent.SmartDnsClientTop{},     // SmartDNS 客户端Top
		DomainTops:       []*ent.SmartDnsDomainTop{},     // SmartDNS 域名Top
	}

	// 查询账号列表
	allAccount, err := global.GvaEntDb.SmartDnsAccount.Query().
		Order(ent.Asc(smartdnsaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageData.Accounts = allAccount

	// 是否需要聚合逻辑 (只有在未指定账号且存在多个账号时才需要 SUM)
	needAggregate := requestParams.CurrentAccountID == 0 && len(pageData.Accounts) > 1

	if !needAggregate {
		if requestParams.ActiveTab == "client" {
			// SmartDNS 客户端Top
			allClientTop, err := global.GvaEntDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldQueryCountAPIValue)).
				Paginate(c, requestParams.Page, requestParams.PageSize)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.ClientTops = allClientTop.Items

			// 分页信息
			pageData.Total = allClientTop.Total

			// 查询出最新更新时间
			firstLastDate, err := global.GvaEntDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldUpdatedAt)).
				Select(smartdnsclienttop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

			// 查询出最大查询次数
			maxQueryCount, err := global.GvaEntDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldQueryCount)).
				Select(smartdnsclienttop.FieldQueryCount).
				First(c)
			if err == nil {
				pageData.MaxQueryCount = maxQueryCount.QueryCount
			}

			// 查询出最大查询次数（API返回值）
			maxQueryCountApi, err := global.GvaEntDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldQueryCountAPIValue)).
				Select(smartdnsclienttop.FieldQueryCountAPIValue).
				First(c)
			if err == nil {
				pageData.MaxQueryCountAPIValue = maxQueryCountApi.QueryCountAPIValue
			}
		}

		if requestParams.ActiveTab == "domain" {
			// SmartDNS 域名Top
			allDomainTop, err := global.GvaEntDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldQueryCountAPIValue)).
				Paginate(c, requestParams.Page, requestParams.PageSize)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.DomainTops = allDomainTop.Items

			// 分页信息
			pageData.Total = allDomainTop.Total

			// 查询出最新更新时间
			firstLastDate, err := global.GvaEntDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldUpdatedAt)).
				Select(smartdnsdomaintop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

			// 查询出最大查询次数
			maxQueryCount, err := global.GvaEntDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldQueryCount)).
				Select(smartdnsdomaintop.FieldQueryCount).
				First(c)
			if err == nil {
				pageData.MaxQueryCount = maxQueryCount.QueryCount
			}

			// 查询出最大查询次数（API返回值）
			maxQueryCountApi, err := global.GvaEntDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldQueryCountAPIValue)).
				Select(smartdnsdomaintop.FieldQueryCountAPIValue).
				First(c)
			if err == nil {
				pageData.MaxQueryCountAPIValue = maxQueryCountApi.QueryCountAPIValue
			}
		}
	} else {
		if requestParams.ActiveTab == "client" {
			// 获取总数
			dates, err := global.GvaEntDb.SmartDnsClientTop.Query().
				Unique(false).
				Select(smartdnsclienttop.FieldClientIP).
				GroupBy(smartdnsclienttop.FieldClientIP).
				Strings(c)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}

			// 查询当前页数据
			var allSmartDnsClientTop []*ent.SmartDnsClientTop
			err = global.GvaEntDb.SmartDnsClientTop.Query().
				Order(ent.Desc(smartdnsclienttop.FieldQueryCountAPIValue)).
				Offset(int((requestParams.Page-1)*requestParams.PageSize)).
				Limit(int(requestParams.PageSize)).
				Modify(func(s *sql.Selector) {
					s.Select(
						// sql.As(sql.Min(smartdnsclienttop.FieldCreatedAt), smartdnsclienttop.FieldCreatedAt),
						// sql.As(sql.Max(smartdnsclienttop.FieldUpdatedAt), smartdnsclienttop.FieldUpdatedAt),
						smartdnsclienttop.FieldID,
						smartdnsclienttop.FieldCreatedAt,
						smartdnsclienttop.FieldUpdatedAt,
						smartdnsclienttop.FieldClientIP,
						sql.As(sql.Sum(smartdnsclienttop.FieldQueryCount), smartdnsclienttop.FieldQueryCount),
						sql.As(sql.Sum(smartdnsclienttop.FieldQueryCountAPIValue), smartdnsclienttop.FieldQueryCountAPIValue),
					).
						GroupBy(smartdnsclienttop.FieldClientIP)
				}).
				Select().
				Scan(c, &allSmartDnsClientTop)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.ClientTops = allSmartDnsClientTop

			// 分页信息
			pageData.Total = int64(len(dates))

			// 查询出最新更新时间
			firstLastDate, err := global.GvaEntDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldUpdatedAt)).
				Select(smartdnsclienttop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

			// 查询出最大查询次数和查询次数（API返回值）
			var maxStats []*ent.SmartDnsClientTop
			err = global.GvaEntDb.SmartDnsClientTop.Query().
				Modify(func(s *sql.Selector) {
					subQuery := sql.Select(
						sql.As(sql.Sum(smartdnsclienttop.FieldQueryCount), "total_"+smartdnsclienttop.FieldQueryCount),
						sql.As(sql.Sum(smartdnsclienttop.FieldQueryCountAPIValue), "total_"+smartdnsclienttop.FieldQueryCountAPIValue),
					).
						From(sql.Table(smartdnsclienttop.Table)).
						GroupBy(smartdnsclienttop.FieldClientIP)

					s.Select(
						sql.As(sql.Max("total_"+smartdnsclienttop.FieldQueryCount), smartdnsclienttop.FieldQueryCount),
						sql.As(sql.Max("total_"+smartdnsclienttop.FieldQueryCountAPIValue), smartdnsclienttop.FieldQueryCountAPIValue),
					).From(subQuery.As("aggregated_results"))
				}).
				Scan(c, &maxStats)
			if err == nil && len(maxStats) > 0 {
				pageData.MaxQueryCount = maxStats[0].QueryCount
				pageData.MaxQueryCountAPIValue = maxStats[0].QueryCountAPIValue
			}

		}

		if requestParams.ActiveTab == "domain" {
			// 获取总数
			dates, err := global.GvaEntDb.SmartDnsDomainTop.Query().
				Unique(false).
				Select(smartdnsdomaintop.FieldDomain).
				GroupBy(smartdnsdomaintop.FieldDomain).
				Strings(c)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}

			// 查询当前页数据
			var allSmartDnsDomainTop []*ent.SmartDnsDomainTop
			err = global.GvaEntDb.SmartDnsDomainTop.Query().
				Order(ent.Desc(smartdnsdomaintop.FieldQueryCountAPIValue)).
				Offset(int((requestParams.Page-1)*requestParams.PageSize)).
				Limit(int(requestParams.PageSize)).
				Modify(func(s *sql.Selector) {
					s.Select(
						// sql.As(sql.Min(smartdnsdomaintop.FieldCreatedAt), smartdnsdomaintop.FieldCreatedAt),
						// sql.As(sql.Max(smartdnsdomaintop.FieldUpdatedAt), smartdnsdomaintop.FieldUpdatedAt),
						smartdnsdomaintop.FieldID,
						smartdnsdomaintop.FieldCreatedAt,
						smartdnsdomaintop.FieldUpdatedAt,
						smartdnsdomaintop.FieldDomain,
						sql.As(sql.Sum(smartdnsdomaintop.FieldQueryCount), smartdnsdomaintop.FieldQueryCount),
						sql.As(sql.Sum(smartdnsdomaintop.FieldQueryCountAPIValue), smartdnsdomaintop.FieldQueryCountAPIValue),
					).
						GroupBy(smartdnsdomaintop.FieldDomain)
				}).
				Select().
				Scan(c, &allSmartDnsDomainTop)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.DomainTops = allSmartDnsDomainTop

			// 分页信息
			pageData.Total = int64(len(dates))

			// 查询出最新更新时间
			firstLastDate, err := global.GvaEntDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldUpdatedAt)).
				Select(smartdnsdomaintop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

			// 查询出最大查询次数和查询次数（API返回值）
			var maxStats []*ent.SmartDnsDomainTop
			err = global.GvaEntDb.SmartDnsDomainTop.Query().
				Modify(func(s *sql.Selector) {
					subQuery := sql.Select(
						sql.As(sql.Sum(smartdnsdomaintop.FieldQueryCount), "total_"+smartdnsdomaintop.FieldQueryCount),
						sql.As(sql.Sum(smartdnsdomaintop.FieldQueryCountAPIValue), "total_"+smartdnsdomaintop.FieldQueryCountAPIValue),
					).
						From(sql.Table(smartdnsdomaintop.Table)).
						GroupBy(smartdnsdomaintop.FieldDomain)

					s.Select(
						sql.As(sql.Max("total_"+smartdnsdomaintop.FieldQueryCount), smartdnsdomaintop.FieldQueryCount),
						sql.As(sql.Max("total_"+smartdnsdomaintop.FieldQueryCountAPIValue), smartdnsdomaintop.FieldQueryCountAPIValue),
					).From(subQuery.As("aggregated_results"))
				}).
				Scan(c, &maxStats)
			if err == nil && len(maxStats) > 0 {
				pageData.MaxQueryCount = maxStats[0].QueryCount
				pageData.MaxQueryCountAPIValue = maxStats[0].QueryCountAPIValue
			}

		}
	}

	// 渲染模板
	renderHTMLWithMenu(
		c,
		filepath.Join("pages", "monitor-smartdns-analysis.html"),
		types.BasePageData[types.MonitorSmartDNSAnalysisResponse]{
			Title: "SmartDNS 深度分析",
			Data:  pageData,
		},
		"monitor-smartdns-analysis",
	)
}
