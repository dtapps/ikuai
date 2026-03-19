package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitorlanip"
	"ikuai/internal/ent/smartdnsaccount"
	"ikuai/internal/ent/smartdnsclienttop"
	"ikuai/internal/ent/smartdnsdnsquery"
	"ikuai/internal/ent/smartdnsdomaintop"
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
		UpdateTime:         time.Time{},                    // 更新时间
		Accounts:           []*ent.SmartDnsAccount{},       // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID, // 当前选中的账号ID
		TotalDnsQueryStats: &ent.SmartDnsDnsQuery{},        // SmartDNS 累计DNS查询次数
		TodayDnsQueryStats: &ent.SmartDnsDnsQuery{},        // SmartDNS 今天DNS查询次数
		DailyDnsQueryStats: []*ent.SmartDnsDnsQuery{},      // SmartDNS 每日DNS查询次数
	}

	// 查询账号列表
	allAccount, err := handlerDb.SmartDnsAccount.Query().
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
		allQuerie, err := handlerDb.SmartDnsDnsQuery.Query().
			WhereIf(requestParams.CurrentAccountID > 0, smartdnsdnsquery.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(smartdnsdnsquery.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DailyDnsQueryStats = allQuerie.Items

		// 分页信息
		pageData.Total = allQuerie.Total
	} else {
		// 获取总数
		dates, err := handlerDb.SmartDnsDnsQuery.Query().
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
		err = handlerDb.SmartDnsDnsQuery.Query().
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
					sql.As(sql.Sum(smartdnsdnsquery.FieldCount), smartdnsdnsquery.FieldCount),
					sql.As(sql.Sum(smartdnsdnsquery.FieldCountDailyDelta), smartdnsdnsquery.FieldCountDailyDelta),
				).
					GroupBy(smartdnsdnsquery.FieldDate)
			}).
			Select().
			Scan(c, &allSmartDnsDnsQuery)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DailyDnsQueryStats = allSmartDnsDnsQuery

		// 分页信息
		pageData.Total = int64(len(dates))
	}

	// 网络配置 DNS服务 累计请求次数
	var totals []*ent.SmartDnsDnsQuery
	err = handlerDb.SmartDnsDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, smartdnsdnsquery.AccountIDEQ(requestParams.CurrentAccountID)).
		Modify(func(s *sql.Selector) {
			s.Select(
				sql.As(sql.Sum(smartdnsdnsquery.FieldCount), smartdnsdnsquery.FieldCount),
				sql.As(sql.Sum(smartdnsdnsquery.FieldCountDailyDelta), smartdnsdnsquery.FieldCountDailyDelta),
			)
		}).
		Select().
		Scan(c, &totals)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	if len(totals) > 0 {
		pageData.TotalDnsQueryStats = totals[0]
	}

	// 查询出最新更新时间
	firstLastDate, err := handlerDb.SmartDnsDnsQuery.Query().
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
		MaxCount:         0,                              // 最大查询次数
		MaxCountAPIValue: 0,                              // 最大查询次数（API返回值）
		Devices:          []*ent.MonitorLanip{},          // 监控中心 终端监控
	}

	// 查询账号列表
	allAccount, err := handlerDb.SmartDnsAccount.Query().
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
			allClientTop, err := handlerDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldCountAPIValue)).
				Paginate(c, requestParams.Page, requestParams.PageSize)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.ClientTops = allClientTop.Items

			// 分页信息
			pageData.Total = allClientTop.Total

			// 查询出最新更新时间
			firstLastDate, err := handlerDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldUpdatedAt)).
				Select(smartdnsclienttop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

			// 查询出最大查询次数
			maxQueryCount, err := handlerDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldCount)).
				Select(smartdnsclienttop.FieldCount).
				First(c)
			if err == nil {
				pageData.MaxCount = maxQueryCount.Count
			}

			// 查询出最大查询次数（API返回值）
			maxQueryCountApi, err := handlerDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldCountAPIValue)).
				Select(smartdnsclienttop.FieldCountAPIValue).
				First(c)
			if err == nil {
				pageData.MaxCountAPIValue = maxQueryCountApi.CountAPIValue
			}
		}

		if requestParams.ActiveTab == "domain" {
			// SmartDNS 域名Top
			allDomainTop, err := handlerDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldCountAPIValue)).
				Paginate(c, requestParams.Page, requestParams.PageSize)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.DomainTops = allDomainTop.Items

			// 分页信息
			pageData.Total = allDomainTop.Total

			// 查询出最新更新时间
			firstLastDate, err := handlerDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldUpdatedAt)).
				Select(smartdnsdomaintop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

			// 查询出最大查询次数
			maxQueryCount, err := handlerDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldCount)).
				Select(smartdnsdomaintop.FieldCount).
				First(c)
			if err == nil {
				pageData.MaxCount = maxQueryCount.Count
			}

			// 查询出最大查询次数（API返回值）
			maxQueryCountApi, err := handlerDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldCountAPIValue)).
				Select(smartdnsdomaintop.FieldCountAPIValue).
				First(c)
			if err == nil {
				pageData.MaxCountAPIValue = maxQueryCountApi.CountAPIValue
			}
		}
	} else {
		if requestParams.ActiveTab == "client" {
			// 获取总数
			dates, err := handlerDb.SmartDnsClientTop.Query().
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
			err = handlerDb.SmartDnsClientTop.Query().
				Order(ent.Desc(smartdnsclienttop.FieldCountAPIValue)).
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
						sql.As(sql.Sum(smartdnsclienttop.FieldCount), smartdnsclienttop.FieldCount),
						sql.As(sql.Sum(smartdnsclienttop.FieldCountAPIValue), smartdnsclienttop.FieldCountAPIValue),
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
			firstLastDate, err := handlerDb.SmartDnsClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsclienttop.FieldUpdatedAt)).
				Select(smartdnsclienttop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

			// 查询出最大查询次数和查询次数（API返回值）
			var maxStats []*ent.SmartDnsClientTop
			err = handlerDb.SmartDnsClientTop.Query().
				Modify(func(s *sql.Selector) {
					subQuery := sql.Select(
						sql.As(sql.Sum(smartdnsclienttop.FieldCount), "total_"+smartdnsclienttop.FieldCount),
						sql.As(sql.Sum(smartdnsclienttop.FieldCountAPIValue), "total_"+smartdnsclienttop.FieldCountAPIValue),
					).
						From(sql.Table(smartdnsclienttop.Table)).
						GroupBy(smartdnsclienttop.FieldClientIP)

					s.Select(
						sql.As(sql.Max("total_"+smartdnsclienttop.FieldCount), smartdnsclienttop.FieldCount),
						sql.As(sql.Max("total_"+smartdnsclienttop.FieldCountAPIValue), smartdnsclienttop.FieldCountAPIValue),
					).From(subQuery.As("aggregated_results"))
				}).
				Scan(c, &maxStats)
			if err == nil && len(maxStats) > 0 {
				pageData.MaxCount = maxStats[0].Count
				pageData.MaxCountAPIValue = maxStats[0].CountAPIValue
			}

		}

		if requestParams.ActiveTab == "domain" {
			// 获取总数
			dates, err := handlerDb.SmartDnsDomainTop.Query().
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
			err = handlerDb.SmartDnsDomainTop.Query().
				Order(ent.Desc(smartdnsdomaintop.FieldCountAPIValue)).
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
						sql.As(sql.Sum(smartdnsdomaintop.FieldCount), smartdnsdomaintop.FieldCount),
						sql.As(sql.Sum(smartdnsdomaintop.FieldCountAPIValue), smartdnsdomaintop.FieldCountAPIValue),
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
			firstLastDate, err := handlerDb.SmartDnsDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, smartdnsdomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(smartdnsdomaintop.FieldUpdatedAt)).
				Select(smartdnsdomaintop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

			// 查询出最大查询次数和查询次数（API返回值）
			var maxStats []*ent.SmartDnsDomainTop
			err = handlerDb.SmartDnsDomainTop.Query().
				Modify(func(s *sql.Selector) {
					subQuery := sql.Select(
						sql.As(sql.Sum(smartdnsdomaintop.FieldCount), "total_"+smartdnsdomaintop.FieldCount),
						sql.As(sql.Sum(smartdnsdomaintop.FieldCountAPIValue), "total_"+smartdnsdomaintop.FieldCountAPIValue),
					).
						From(sql.Table(smartdnsdomaintop.Table)).
						GroupBy(smartdnsdomaintop.FieldDomain)

					s.Select(
						sql.As(sql.Max("total_"+smartdnsdomaintop.FieldCount), smartdnsdomaintop.FieldCount),
						sql.As(sql.Max("total_"+smartdnsdomaintop.FieldCountAPIValue), smartdnsdomaintop.FieldCountAPIValue),
					).From(subQuery.As("aggregated_results"))
				}).
				Scan(c, &maxStats)
			if err == nil && len(maxStats) > 0 {
				pageData.MaxCount = maxStats[0].Count
				pageData.MaxCountAPIValue = maxStats[0].CountAPIValue
			}

		}
	}

	if requestParams.ActiveTab == "client" {
		// 准备需要查询的设备IP
		var deviceIps []string
		for _, item := range pageData.ClientTops {
			if item.ClientIP != "" {
				deviceIps = append(deviceIps, item.ClientIP)
			}
		}
		allDevice, err := handlerDb.MonitorLanip.Query().
			Where(monitorlanip.Or(
				monitorlanip.IPAddrIn(deviceIps...),
				monitorlanip.LinkAddrIn(deviceIps...),
			)).
			All(c)
		if err == nil {
			pageData.Devices = allDevice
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
