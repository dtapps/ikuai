package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaimonitorlanip"
	"ikuai/internal/ent/smartdnsaccount"
	"ikuai/internal/ent/smartdnsclienttop"
	"ikuai/internal/ent/smartdnsdailystats"
	"ikuai/internal/ent/smartdnsdomaintop"
	"ikuai/internal/ent/smartdnsstatstotal"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"log/slog"
	"net/http"
	"path/filepath"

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

	// 是否为HX请求
	isHXRequest := c.GetHeader("HX-Request") == "true"

	// 准备页面数据
	pageData := types.MonitorSmartDNSResponse{
		CommonPageResponse: types.CommonPageResponse[ent.SmartDnsDailyStats, any]{
			List:     []ent.SmartDnsDailyStats{},
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
			Total:    0,
		}, // 分页
		Accounts:           []*ent.SmartDnsAccount{},       // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID, // 当前选中的账号ID
		TotalDnsQueryStats: &ent.SmartDnsStatsTotal{},      // SmartDNS 累计DNS查询次数
		TodayDnsQueryStats: &ent.SmartDnsDailyStats{},      // SmartDNS 今天DNS查询次数
		DailyDnsQueryStats: []*ent.SmartDnsDailyStats{},    // SmartDNS 每日DNS查询次数
	}

	// 查询账号列表或账号总数
	if !isHXRequest {
		allAccount, err := handlerDb.SmartDnsAccount.Query().
			Order(ent.Asc(smartdnsaccount.FieldID)).
			All(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.Accounts = allAccount
		pageData.AccountCount = int64(len(allAccount))
	} else {
		accountCount, _ := handlerDb.SmartDnsAccount.Query().
			Count(c)
		pageData.AccountCount = int64(accountCount)
	}

	// 是否需要聚合逻辑 只有当 ID 是 0（代表全部） 且 账号总数确实大于 1 时，才需要执行聚合 SQL
	needAggregate := (requestParams.CurrentAccountID == 0) && pageData.AccountCount > 1
	handlerLogger.DebugContext(c, "是否需要聚合逻辑",
		slog.String("path", c.Request.URL.Path),
		slog.Uint64("accountID", requestParams.CurrentAccountID),
		slog.Uint64("accountCount", uint64(pageData.AccountCount)),
		slog.Bool("needAggregate", needAggregate),
	)

	// 网络配置 DNS服务 累计请求次数
	if !needAggregate {
		total, err := handlerDb.SmartDnsStatsTotal.Query().
			WhereIf(requestParams.CurrentAccountID > 0, smartdnsstatstotal.AccountIDEQ(requestParams.CurrentAccountID)).
			First(c)
		if err == nil {
			pageData.TotalDnsQueryStats = total
		}
	} else {
		var totals []*ent.SmartDnsStatsTotal
		err := handlerDb.SmartDnsStatsTotal.Query().
			WhereIf(requestParams.CurrentAccountID > 0, smartdnsstatstotal.AccountIDEQ(requestParams.CurrentAccountID)).
			Modify(func(s *sql.Selector) {
				s.Select(
					sql.As(sql.Sum(smartdnsstatstotal.FieldTotalQueryCount), smartdnsstatstotal.FieldTotalQueryCount),
					sql.As(sql.Sum(smartdnsstatstotal.FieldTotalQueryCountAPIValue), smartdnsstatstotal.FieldTotalQueryCountAPIValue),
					sql.As(sql.Sum(smartdnsstatstotal.FieldBlockQueryCount), smartdnsstatstotal.FieldBlockQueryCount),
					sql.As(sql.Sum(smartdnsstatstotal.FieldBlockQueryCountAPIValue), smartdnsstatstotal.FieldBlockQueryCountAPIValue),
					sql.As(sql.Sum(smartdnsstatstotal.FieldCacheHitRate), smartdnsstatstotal.FieldCacheHitRate),
					sql.As(sql.Sum(smartdnsstatstotal.FieldCacheHitRateAPIValue), smartdnsstatstotal.FieldCacheHitRateAPIValue),
					sql.As(sql.Sum(smartdnsstatstotal.FieldCacheNumber), smartdnsstatstotal.FieldCacheNumber),
					sql.As(sql.Sum(smartdnsstatstotal.FieldCacheNumberAPIValue), smartdnsstatstotal.FieldCacheNumberAPIValue),
					sql.As(sql.Sum(smartdnsstatstotal.FieldCacheMemorySize), smartdnsstatstotal.FieldCacheMemorySize),
					sql.As(sql.Sum(smartdnsstatstotal.FieldCacheMemorySizeAPIValue), smartdnsstatstotal.FieldCacheMemorySizeAPIValue),
					sql.As(sql.Sum(smartdnsstatstotal.FieldAvgQueryTime), smartdnsstatstotal.FieldAvgQueryTime),
					sql.As(sql.Sum(smartdnsstatstotal.FieldAvgQueryTimeAPIValue), smartdnsstatstotal.FieldAvgQueryTimeAPIValue),
				)
			}).
			Select().
			Scan(c, &totals)
		if err == nil && len(totals) > 0 {
			pageData.TotalDnsQueryStats = totals[0]
		}
	}

	// SmartDNS DNS查询次数
	if !needAggregate {
		lists, err := handlerDb.SmartDnsDailyStats.Query().
			WhereIf(requestParams.CurrentAccountID > 0, smartdnsdailystats.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(smartdnsdailystats.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DailyDnsQueryStats = lists.Items

		// 分页信息
		pageData.Total = lists.Total
	} else {
		// 获取总数
		dates, err := handlerDb.SmartDnsDailyStats.Query().
			Unique(false).
			Select(smartdnsdailystats.FieldDate).
			GroupBy(smartdnsdailystats.FieldDate).
			Strings(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 查询当前页数据
		var lists []*ent.SmartDnsDailyStats
		err = handlerDb.SmartDnsDailyStats.Query().
			Order(ent.Desc(smartdnsdailystats.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					smartdnsdailystats.FieldID,
					smartdnsdailystats.FieldCreatedAt,
					smartdnsdailystats.FieldUpdatedAt,
					smartdnsdailystats.FieldDate,
					sql.As(sql.Sum(smartdnsdailystats.FieldQueryCount), smartdnsdailystats.FieldQueryCount),
					sql.As(sql.Sum(smartdnsdailystats.FieldQueryCountDailyDelta), smartdnsdailystats.FieldQueryCountDailyDelta),
				).
					GroupBy(smartdnsdailystats.FieldDate)
			}).
			Select().
			Scan(c, &lists)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DailyDnsQueryStats = lists

		// 分页信息
		pageData.Total = int64(len(dates))
	}

	// 渲染模板
	renderHTMLWithMenuAndHXRequest(
		c,
		filepath.Join("pages", "monitor-smartdns.html"),
		filepath.Join("fragments", "monitor-smartdns-table.html"),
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

	// 是否为HX请求
	// isHXRequest := c.GetHeader("HX-Request") == "true"

	// 准备页面数据
	pageData := types.MonitorSmartDNSAnalysisResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
			Total:    0,
		}, // 分页
		Accounts:         []*ent.SmartDnsAccount{},       // 账号列表
		ActiveTab:        requestParams.ActiveTab,        // 当前选中的tab
		CurrentAccountID: requestParams.CurrentAccountID, // 当前选中的账号ID
		ClientTops:       []*ent.SmartDnsClientTop{},     // SmartDNS 客户端Top
		DomainTops:       []*ent.SmartDnsDomainTop{},     // SmartDNS 域名Top
		MaxCount:         0,                              // 最大查询次数
		MaxCountAPIValue: 0,                              // 最大查询次数（API返回值）
		Devices:          []*ent.IkuaiMonitorLanip{},     // 监控中心 终端监控
	}

	// 查询账号列表或账号总数
	// if !isHXRequest {
	allAccount, err := handlerDb.SmartDnsAccount.Query().
		Order(ent.Asc(smartdnsaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageData.Accounts = allAccount
	pageData.AccountCount = int64(len(allAccount))
	// } else {
	// 	accountCount, _ := handlerDb.SmartDnsAccount.Query().
	// 		Count(c)
	// 	pageData.AccountCount = int64(accountCount)
	// }

	// 是否需要聚合逻辑 只有当 ID 是 0（代表全部） 且 账号总数确实大于 1 时，才需要执行聚合 SQL
	needAggregate := (requestParams.CurrentAccountID == 0) && pageData.AccountCount > 1
	handlerLogger.DebugContext(c, "是否需要聚合逻辑",
		slog.String("path", c.Request.URL.Path),
		slog.Uint64("accountID", requestParams.CurrentAccountID),
		slog.Uint64("accountCount", uint64(pageData.AccountCount)),
		slog.Bool("needAggregate", needAggregate),
	)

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
		allDevice, err := handlerDb.IkuaiMonitorLanip.Query().
			Where(ikuaimonitorlanip.Or(
				ikuaimonitorlanip.IPAddrIn(deviceIps...),
				ikuaimonitorlanip.LinkAddrIn(deviceIps...),
			)).
			All(c)
		if err == nil {
			pageData.Devices = allDevice
		}
	}

	// 渲染模板
	renderHTMLWithMenuAndHXRequest(
		c,
		filepath.Join("pages", "monitor-smartdns-analysis.html"),
		filepath.Join("fragments", "monitor-smartdns-analysis-content.html"),
		types.BasePageData[types.MonitorSmartDNSAnalysisResponse]{
			Title: "SmartDNS 深度分析",
			Data:  pageData,
		},
		"monitor-smartdns-analysis",
	)
}
