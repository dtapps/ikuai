package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/adguardhomeaccount"
	"ikuai/internal/ent/adguardhomeclienttop"
	"ikuai/internal/ent/adguardhomedailystats"
	"ikuai/internal/ent/adguardhomedomaintop"
	"ikuai/internal/ent/adguardhomestatstotal"
	"ikuai/internal/ent/ikuaimonitorlanip"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"log/slog"
	"net/http"
	"path/filepath"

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

	// 是否为HX请求
	isHXRequest := c.GetHeader("HX-Request") == "true"

	// 准备页面数据
	pageData := types.MonitorAdGuardHomeResponse{
		CommonPageResponse: types.CommonPageResponse[ent.AdGuardHomeDailyStats, any]{
			List:     []ent.AdGuardHomeDailyStats{},
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
			Total:    0,
		}, // 分页
		Accounts:           []*ent.AdGuardHomeAccount{},    // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID, // 当前选中的账号ID
		TotalDnsQueryStats: &ent.AdGuardHomeStatsTotal{},   // AdGuardHome 累计DNS查询次数
		TodayDnsQueryStats: &ent.AdGuardHomeDailyStats{},   // AdGuardHome 今天DNS查询次数
		DailyDnsQueryStats: []*ent.AdGuardHomeDailyStats{}, // AdGuardHome 每日DNS查询次数
	}

	// 查询账号列表或账号总数
	if !isHXRequest {
		allAccount, err := handlerDb.AdGuardHomeAccount.Query().
			Order(ent.Asc(adguardhomeaccount.FieldID)).
			All(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.Accounts = allAccount
		pageData.AccountCount = int64(len(allAccount))
	} else {
		accountCount, _ := handlerDb.AdGuardHomeAccount.Query().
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
		total, err := handlerDb.AdGuardHomeStatsTotal.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomestatstotal.AccountIDEQ(requestParams.CurrentAccountID)).
			First(c)
		if err == nil {
			pageData.TotalDnsQueryStats = total
		}
	} else {
		var totals []*ent.AdGuardHomeStatsTotal
		err := handlerDb.AdGuardHomeStatsTotal.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomestatstotal.AccountIDEQ(requestParams.CurrentAccountID)).
			Modify(func(s *sql.Selector) {
				s.Select(
					sql.As(sql.Sum(adguardhomestatstotal.FieldDNSQueries), adguardhomestatstotal.FieldDNSQueries),
					sql.As(sql.Sum(adguardhomestatstotal.FieldDNSQueriesAPIValue), adguardhomestatstotal.FieldDNSQueriesAPIValue),
					sql.As(sql.Sum(adguardhomestatstotal.FieldBlockedFiltering), adguardhomestatstotal.FieldBlockedFiltering),
					sql.As(sql.Sum(adguardhomestatstotal.FieldBlockedFilteringAPIValue), adguardhomestatstotal.FieldBlockedFilteringAPIValue),
					sql.As(sql.Sum(adguardhomestatstotal.FieldReplacedSafebrowsing), adguardhomestatstotal.FieldReplacedSafebrowsing),
					sql.As(sql.Sum(adguardhomestatstotal.FieldReplacedSafebrowsingAPIValue), adguardhomestatstotal.FieldReplacedSafebrowsingAPIValue),
					sql.As(sql.Sum(adguardhomestatstotal.FieldReplacedParental), adguardhomestatstotal.FieldReplacedParental),
					sql.As(sql.Sum(adguardhomestatstotal.FieldReplacedParentalAPIValue), adguardhomestatstotal.FieldReplacedParentalAPIValue),
					sql.As(sql.Sum(adguardhomestatstotal.FieldReplacedSafesearch), adguardhomestatstotal.FieldReplacedSafesearch),
					sql.As(sql.Sum(adguardhomestatstotal.FieldReplacedSafesearchAPIValue), adguardhomestatstotal.FieldReplacedSafesearchAPIValue),
				)
			}).
			Select().
			Scan(c, &totals)
		if err == nil && len(totals) > 0 {
			pageData.TotalDnsQueryStats = totals[0]
		}
	}

	// AdGuardHome DNS查询次数
	if !needAggregate {
		lists, err := handlerDb.AdGuardHomeDailyStats.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomedailystats.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomedailystats.FieldDate)).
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
		dates, err := handlerDb.AdGuardHomeDailyStats.Query().
			Unique(false).
			Select(adguardhomedailystats.FieldDate).
			GroupBy(adguardhomedailystats.FieldDate).
			Strings(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 查询当前页数据
		var lists []*ent.AdGuardHomeDailyStats
		err = handlerDb.AdGuardHomeDailyStats.Query().
			Order(ent.Desc(adguardhomedailystats.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					adguardhomedailystats.FieldID,
					adguardhomedailystats.FieldCreatedAt,
					adguardhomedailystats.FieldUpdatedAt,
					adguardhomedailystats.FieldDate,
					sql.As(sql.Sum(adguardhomedailystats.FieldDNSQueries), adguardhomedailystats.FieldDNSQueries),
					sql.As(sql.Sum(adguardhomedailystats.FieldDNSQueriesDailyDelta), adguardhomedailystats.FieldDNSQueriesDailyDelta),
					sql.As(sql.Sum(adguardhomedailystats.FieldBlockedFiltering), adguardhomedailystats.FieldBlockedFiltering),
					sql.As(sql.Sum(adguardhomedailystats.FieldBlockedFilteringDailyDelta), adguardhomedailystats.FieldBlockedFilteringDailyDelta),
					sql.As(sql.Sum(adguardhomedailystats.FieldReplacedSafebrowsing), adguardhomedailystats.FieldReplacedSafebrowsing),
					sql.As(sql.Sum(adguardhomedailystats.FieldReplacedSafebrowsingDailyDelta), adguardhomedailystats.FieldReplacedSafebrowsingDailyDelta),
					sql.As(sql.Sum(adguardhomedailystats.FieldReplacedParental), adguardhomedailystats.FieldReplacedParental),
					sql.As(sql.Sum(adguardhomedailystats.FieldReplacedParentalDailyDelta), adguardhomedailystats.FieldReplacedParentalDailyDelta),
				).
					GroupBy(adguardhomedailystats.FieldDate)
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
		filepath.Join("pages", "monitor-adguardhome.html"),
		filepath.Join("fragments", "monitor-adguardhome-table.html"),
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

	// 是否为HX请求
	// isHXRequest := c.GetHeader("HX-Request") == "true"

	// 准备页面数据
	pageData := types.MonitorAdGuardHomeAnalysisResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
			Total:    0,
		}, // 分页
		Accounts:         []*ent.AdGuardHomeAccount{},    // 账号列表
		ActiveTab:        requestParams.ActiveTab,        // 当前选中的tab
		CurrentAccountID: requestParams.CurrentAccountID, // 当前选中的账号ID
		ClientTops:       []*ent.AdGuardHomeClientTop{},  // AdGuardHome 客户端Top
		DomainTops:       []*ent.AdGuardHomeDomainTop{},  // AdGuardHome 域名Top
		MaxCount:         0,                              // 最大查询次数
		MaxCountAPIValue: 0,                              // 最大查询次数（API返回值）
		Devices:          []*ent.IkuaiMonitorLanip{},     // 监控中心 终端监控
	}

	// 查询账号列表或账号总数
	// if !isHXRequest {
	allAccount, err := handlerDb.AdGuardHomeAccount.Query().
		Order(ent.Asc(adguardhomeaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageData.Accounts = allAccount
	pageData.AccountCount = int64(len(allAccount))
	// } else {
	// 	accountCount, _ := handlerDb.AdGuardHomeAccount.Query().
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
			// AdGuardHome 客户端Top
			allClientTop, err := handlerDb.AdGuardHomeClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomeclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomeclienttop.FieldCountAPIValue)).
				Paginate(c, requestParams.Page, requestParams.PageSize)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.ClientTops = allClientTop.Items

			// 分页信息
			pageData.Total = allClientTop.Total

			// 查询出最大查询次数
			maxQueryCount, err := handlerDb.AdGuardHomeClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomeclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomeclienttop.FieldCount)).
				Select(adguardhomeclienttop.FieldCount).
				First(c)
			if err == nil {
				pageData.MaxCount = maxQueryCount.Count
			}

			// 查询出最大查询次数（API返回值）
			maxQueryCountApi, err := handlerDb.AdGuardHomeClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomeclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomeclienttop.FieldCountAPIValue)).
				Select(adguardhomeclienttop.FieldCountAPIValue).
				First(c)
			if err == nil {
				pageData.MaxCountAPIValue = maxQueryCountApi.CountAPIValue
			}
		}

		if requestParams.ActiveTab == "domain" {
			// AdGuardHome 域名Top
			allDomainTop, err := handlerDb.AdGuardHomeDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomedomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomedomaintop.FieldCountAPIValue)).
				Paginate(c, requestParams.Page, requestParams.PageSize)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.DomainTops = allDomainTop.Items

			// 分页信息
			pageData.Total = allDomainTop.Total

			// 查询出最大查询次数
			maxQueryCount, err := handlerDb.AdGuardHomeDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomedomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomedomaintop.FieldCount)).
				Select(adguardhomedomaintop.FieldCount).
				First(c)
			if err == nil {
				pageData.MaxCount = maxQueryCount.Count
			}

			// 查询出最大查询次数（API返回值）
			maxQueryCountApi, err := handlerDb.AdGuardHomeDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomedomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomedomaintop.FieldCountAPIValue)).
				Select(adguardhomedomaintop.FieldCountAPIValue).
				First(c)
			if err == nil {
				pageData.MaxCountAPIValue = maxQueryCountApi.CountAPIValue
			}
		}
	} else {
		if requestParams.ActiveTab == "client" {
			// 获取总数
			dates, err := handlerDb.AdGuardHomeClientTop.Query().
				Unique(false).
				Select(adguardhomeclienttop.FieldClientIP).
				GroupBy(adguardhomeclienttop.FieldClientIP).
				Strings(c)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}

			// 查询当前页数据
			var allAdGuardHomeClientTop []*ent.AdGuardHomeClientTop
			err = handlerDb.AdGuardHomeClientTop.Query().
				Order(ent.Desc(adguardhomeclienttop.FieldCountAPIValue)).
				Offset(int((requestParams.Page-1)*requestParams.PageSize)).
				Limit(int(requestParams.PageSize)).
				Modify(func(s *sql.Selector) {
					s.Select(
						adguardhomeclienttop.FieldID,
						adguardhomeclienttop.FieldCreatedAt,
						adguardhomeclienttop.FieldUpdatedAt,
						adguardhomeclienttop.FieldClientIP,
						sql.As(sql.Sum(adguardhomeclienttop.FieldCount), adguardhomeclienttop.FieldCount),
						sql.As(sql.Sum(adguardhomeclienttop.FieldCountAPIValue), adguardhomeclienttop.FieldCountAPIValue),
					).
						GroupBy(adguardhomeclienttop.FieldClientIP)
				}).
				Select().
				Scan(c, &allAdGuardHomeClientTop)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.ClientTops = allAdGuardHomeClientTop

			// 分页信息
			pageData.Total = int64(len(dates))

			// 查询出最大查询次数和查询次数（API返回值）
			var maxStats []*ent.AdGuardHomeClientTop
			err = handlerDb.AdGuardHomeClientTop.Query().
				Modify(func(s *sql.Selector) {
					subQuery := sql.Select(
						sql.As(sql.Sum(adguardhomeclienttop.FieldCount), "total_"+adguardhomeclienttop.FieldCount),
						sql.As(sql.Sum(adguardhomeclienttop.FieldCountAPIValue), "total_"+adguardhomeclienttop.FieldCountAPIValue),
					).
						From(sql.Table(adguardhomeclienttop.Table)).
						GroupBy(adguardhomeclienttop.FieldClientIP)

					s.Select(
						sql.As(sql.Max("total_"+adguardhomeclienttop.FieldCount), adguardhomeclienttop.FieldCount),
						sql.As(sql.Max("total_"+adguardhomeclienttop.FieldCountAPIValue), adguardhomeclienttop.FieldCountAPIValue),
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
			dates, err := handlerDb.AdGuardHomeDomainTop.Query().
				Unique(false).
				Select(adguardhomedomaintop.FieldDomain).
				GroupBy(adguardhomedomaintop.FieldDomain).
				Strings(c)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}

			// 查询当前页数据
			var allAdGuardHomeDomainTop []*ent.AdGuardHomeDomainTop
			err = handlerDb.AdGuardHomeDomainTop.Query().
				Order(ent.Desc(adguardhomedomaintop.FieldCountAPIValue)).
				Offset(int((requestParams.Page-1)*requestParams.PageSize)).
				Limit(int(requestParams.PageSize)).
				Modify(func(s *sql.Selector) {
					s.Select(
						adguardhomedomaintop.FieldID,
						adguardhomedomaintop.FieldCreatedAt,
						adguardhomedomaintop.FieldUpdatedAt,
						adguardhomedomaintop.FieldDomain,
						sql.As(sql.Sum(adguardhomedomaintop.FieldCount), adguardhomedomaintop.FieldCount),
						sql.As(sql.Sum(adguardhomedomaintop.FieldCountAPIValue), adguardhomedomaintop.FieldCountAPIValue),
					).
						GroupBy(adguardhomedomaintop.FieldDomain)
				}).
				Select().
				Scan(c, &allAdGuardHomeDomainTop)
			if err != nil {
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			pageData.DomainTops = allAdGuardHomeDomainTop

			// 分页信息
			pageData.Total = int64(len(dates))

			// 查询出最大查询次数和查询次数（API返回值）
			var maxStats []*ent.AdGuardHomeDomainTop
			err = handlerDb.AdGuardHomeDomainTop.Query().
				Modify(func(s *sql.Selector) {
					subQuery := sql.Select(
						sql.As(sql.Sum(adguardhomedomaintop.FieldCount), "total_"+adguardhomedomaintop.FieldCount),
						sql.As(sql.Sum(adguardhomedomaintop.FieldCountAPIValue), "total_"+adguardhomedomaintop.FieldCountAPIValue),
					).
						From(sql.Table(adguardhomedomaintop.Table)).
						GroupBy(adguardhomedomaintop.FieldDomain)

					s.Select(
						sql.As(sql.Max("total_"+adguardhomedomaintop.FieldCount), adguardhomedomaintop.FieldCount),
						sql.As(sql.Max("total_"+adguardhomedomaintop.FieldCountAPIValue), adguardhomedomaintop.FieldCountAPIValue),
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
		filepath.Join("pages", "monitor-adguardhome-analysis.html"),
		filepath.Join("fragments", "monitor-adguardhome-analysis-content.html"),
		types.BasePageData[types.MonitorAdGuardHomeAnalysisResponse]{
			Title: "AdGuardHome 深度分析",
			Data:  pageData,
		},
		"monitor-adguardhome-analysis",
	)
}
