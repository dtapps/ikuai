package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/adguardhomeaccount"
	"ikuai/internal/ent/adguardhomeclienttop"
	"ikuai/internal/ent/adguardhomednsquery"
	"ikuai/internal/ent/adguardhomedomaintop"
	"ikuai/internal/ent/monitorlanip"
	"ikuai/internal/ent/smartdnsdnsquery"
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
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
		}, // 分页
		UpdateTime:         time.Time{},                    // 更新时间
		Accounts:           []*ent.AdGuardHomeAccount{},    // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID, // 当前选中的账号ID
		TotalDnsQueryStats: &ent.AdGuardHomeDnsQuery{},     // AdGuardHome 累计DNS查询次数
		TodayDnsQueryStats: &ent.AdGuardHomeDnsQuery{},     // AdGuardHome 今天DNS查询次数
		DailyDnsQueryStats: []*ent.AdGuardHomeDnsQuery{},   // AdGuardHome 每日DNS查询次数
	}

	// 查询账号列表
	allAccount, err := handlerDb.AdGuardHomeAccount.Query().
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
	if !needAggregate {
		allQuerie, err := handlerDb.AdGuardHomeDnsQuery.Query().
			WhereIf(requestParams.CurrentAccountID > 0, adguardhomednsquery.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(adguardhomednsquery.FieldDate)).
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
		var allAdGuardHomeDnsQuery []*ent.AdGuardHomeDnsQuery
		err = handlerDb.AdGuardHomeDnsQuery.Query().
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
					sql.As(sql.Sum(adguardhomednsquery.FieldCountDailyDelta), adguardhomednsquery.FieldCountDailyDelta),
				).
					GroupBy(adguardhomednsquery.FieldDate)
			}).
			Select().
			Scan(c, &allAdGuardHomeDnsQuery)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DailyDnsQueryStats = allAdGuardHomeDnsQuery

		// 分页信息
		pageData.Total = int64(len(dates))
	}

	// 网络配置 DNS服务 累计请求次数
	var totals []*ent.AdGuardHomeDnsQuery
	err = handlerDb.AdGuardHomeDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, adguardhomednsquery.AccountIDEQ(requestParams.CurrentAccountID)).
		Modify(func(s *sql.Selector) {
			s.Select(
				sql.As(sql.Sum(adguardhomednsquery.FieldCount), adguardhomednsquery.FieldCount),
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
		pageData.TotalDnsQueryStats = totals[0]
	}

	// 查询出最新更新时间
	firstLastDate, err := handlerDb.AdGuardHomeDnsQuery.Query().
		WhereIf(requestParams.CurrentAccountID > 0, adguardhomednsquery.AccountIDEQ(requestParams.CurrentAccountID)).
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
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
		}, // 分页
		UpdateTime:       time.Time{},                    // 更新时间
		Accounts:         []*ent.AdGuardHomeAccount{},    // 账号列表
		ActiveTab:        requestParams.ActiveTab,        // 当前选中的tab
		CurrentAccountID: requestParams.CurrentAccountID, // 当前选中的账号ID
		ClientTops:       []*ent.AdGuardHomeClientTop{},  // AdGuardHome 客户端Top
		DomainTops:       []*ent.AdGuardHomeDomainTop{},  // AdGuardHome 域名Top
		MaxCount:         0,                              // 最大查询次数
		MaxCountAPIValue: 0,                              // 最大查询次数（API返回值）
		Devices:          []*ent.MonitorLanip{},          // 监控中心 终端监控
	}

	// 查询账号列表
	allAccount, err := handlerDb.AdGuardHomeAccount.Query().
		Order(ent.Asc(adguardhomeaccount.FieldID)).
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

			// 查询出最新更新时间
			firstLastDate, err := handlerDb.AdGuardHomeClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomeclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomeclienttop.FieldUpdatedAt)).
				Select(adguardhomeclienttop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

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

			// 查询出最新更新时间
			firstLastDate, err := handlerDb.AdGuardHomeDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomedomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomedomaintop.FieldUpdatedAt)).
				Select(adguardhomedomaintop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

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
						// sql.As(sql.Min(adguardhomeclienttop.FieldCreatedAt), adguardhomeclienttop.FieldCreatedAt),
						// sql.As(sql.Max(adguardhomeclienttop.FieldUpdatedAt), adguardhomeclienttop.FieldUpdatedAt),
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

			// 查询出最新更新时间
			firstLastDate, err := handlerDb.AdGuardHomeClientTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomeclienttop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomeclienttop.FieldUpdatedAt)).
				Select(adguardhomeclienttop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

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
						// sql.As(sql.Min(adguardhomedomaintop.FieldCreatedAt), adguardhomedomaintop.FieldCreatedAt),
						// sql.As(sql.Max(adguardhomedomaintop.FieldUpdatedAt), adguardhomedomaintop.FieldUpdatedAt),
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

			// 查询出最新更新时间
			firstLastDate, err := handlerDb.AdGuardHomeDomainTop.Query().
				WhereIf(requestParams.CurrentAccountID > 0, adguardhomedomaintop.AccountIDEQ(requestParams.CurrentAccountID)).
				Order(ent.Desc(adguardhomedomaintop.FieldUpdatedAt)).
				Select(adguardhomedomaintop.FieldUpdatedAt).
				First(c)
			if err == nil {
				pageData.UpdateTime = firstLastDate.UpdatedAt
			}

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
		filepath.Join("pages", "monitor-adguardhome-analysis.html"),
		types.BasePageData[types.MonitorAdGuardHomeAnalysisResponse]{
			Title: "AdGuardHome 深度分析",
			Data:  pageData,
		},
		"monitor-adguardhome-analysis",
	)
}
