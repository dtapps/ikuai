package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/account"
	"ikuai/internal/ent/dnsdnscache"
	"ikuai/internal/ent/monitorsystemconnnum"
	"ikuai/internal/ent/monitorsystemonterminal"
	"ikuai/internal/ent/monitorsystemratestat"
	"ikuai/internal/global"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/gin-gonic/gin"
	"go.dtapp.net/library/utils/gotime"
)

// MonitorLoad 系统负载监控
func MonitorLoad(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorLoadRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 准备页面数据
	pageData := types.MonitorLoadResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
		}, // 分页
		UpdateTime:         time.Time{},                      // 更新时间
		Accounts:           []*ent.Account{},                 // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID,   // 当前选中的账号ID
		ConnTodayStats:     &ent.MonitorSystemConnNum{},      // 监控中心 负载监控 网络连接数 今天
		TerminalTodayStats: &ent.MonitorSystemOnTerminal{},   // 监控中心 负载监控 在线终端 今天
		RateTodayStats:     &ent.MonitorSystemRateStat{},     // 监控中心 负载监控 总转发包数/网络负载 今天
		ConnDailyStats:     []*ent.MonitorSystemConnNum{},    // 监控中心 负载监控 网络连接数 每日
		TerminalDailyStats: []*ent.MonitorSystemOnTerminal{}, // 监控中心 负载监控 在线终端 每日
		RateDailyStats:     []*ent.MonitorSystemRateStat{},   // 监控中心 负载监控 总转发包数/网络负载 每日
	}

	day := gotime.Current().StartOfDay().Time

	// 查询账号列表
	allAccount, err := global.GvaEntDb.Account.Query().
		Order(ent.Asc(account.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageData.Accounts = allAccount

	// 是否需要聚合逻辑 (只有在未指定账号且存在多个账号时才需要 SUM)
	needAggregate := requestParams.CurrentAccountID == 0 && len(pageData.Accounts) > 1

	// 监控中心 负载监控 网络连接数
	if !needAggregate {
		allConnStats, err := global.GvaEntDb.MonitorSystemConnNum.Query().
			WhereIf(requestParams.CurrentAccountID > 0, monitorsystemconnnum.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(monitorsystemconnnum.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.ConnDailyStats = allConnStats.Items

		// 查询今天
		connTodayStats, err := global.GvaEntDb.MonitorSystemConnNum.Query().
			WhereIf(requestParams.CurrentAccountID > 0, monitorsystemconnnum.AccountIDEQ(requestParams.CurrentAccountID)).
			Where(monitorsystemconnnum.Date(day)).
			First(c)
		if err == nil {
			pageData.ConnTodayStats = connTodayStats
		}
	} else {
		// 查询当前页数据
		var allMonitorSystemConnNum []*ent.MonitorSystemConnNum
		err = global.GvaEntDb.MonitorSystemConnNum.Query().
			Order(ent.Desc(monitorsystemconnnum.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					// sql.As(sql.Min(monitorsystemconnnum.FieldCreatedAt), monitorsystemconnnum.FieldCreatedAt),
					// sql.As(sql.Max(monitorsystemconnnum.FieldUpdatedAt), monitorsystemconnnum.FieldUpdatedAt),
					monitorsystemconnnum.FieldID,
					monitorsystemconnnum.FieldCreatedAt,
					monitorsystemconnnum.FieldUpdatedAt,
					monitorsystemconnnum.FieldDate,
					sql.As(sql.Sum(monitorsystemconnnum.FieldConnNum), monitorsystemconnnum.FieldConnNum),
					sql.As(sql.Sum(monitorsystemconnnum.FieldConnNumDailyDelta), monitorsystemconnnum.FieldConnNumDailyDelta),
				).
					GroupBy(dnsdnscache.FieldDate)
			}).
			Select().
			Scan(c, &allMonitorSystemConnNum)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.ConnDailyStats = allMonitorSystemConnNum

		// 查询今天
		var connTodayStats []*ent.MonitorSystemConnNum
		err = global.GvaEntDb.MonitorSystemConnNum.Query().
			Where(monitorsystemconnnum.Date(day)).
			Modify(func(s *sql.Selector) {
				s.Select(
					monitorsystemconnnum.FieldDate,
					sql.As(sql.Sum(monitorsystemconnnum.FieldConnNum), monitorsystemconnnum.FieldConnNum),
					sql.As(sql.Sum(monitorsystemconnnum.FieldConnNumDailyDelta), monitorsystemconnnum.FieldConnNumDailyDelta),
				)
			}).
			Scan(c, &connTodayStats)
		if err == nil && len(connTodayStats) > 0 {
			pageData.ConnTodayStats = connTodayStats[0]
		}
	}

	// 监控中心 负载监控 在线终端
	if !needAggregate {
		allTerminalStats, err := global.GvaEntDb.MonitorSystemOnTerminal.Query().
			WhereIf(requestParams.CurrentAccountID > 0, monitorsystemonterminal.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(monitorsystemonterminal.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.TerminalDailyStats = allTerminalStats.Items

		// 查询今天
		terminalTodayStats, err := global.GvaEntDb.MonitorSystemOnTerminal.Query().
			WhereIf(requestParams.CurrentAccountID > 0, monitorsystemonterminal.AccountIDEQ(requestParams.CurrentAccountID)).
			Where(monitorsystemonterminal.Date(day)).
			First(c)
		if err == nil {
			pageData.TerminalTodayStats = terminalTodayStats
		}
	} else {
		// 查询当前页数据
		var allMonitorSystemOnTerminal []*ent.MonitorSystemOnTerminal
		err = global.GvaEntDb.MonitorSystemOnTerminal.Query().
			Order(ent.Desc(monitorsystemonterminal.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					// sql.As(sql.Min(monitorsystemonterminal.FieldCreatedAt), monitorsystemonterminal.FieldCreatedAt),
					// sql.As(sql.Max(monitorsystemonterminal.FieldUpdatedAt), monitorsystemonterminal.FieldUpdatedAt),
					monitorsystemonterminal.FieldID,
					monitorsystemonterminal.FieldCreatedAt,
					monitorsystemonterminal.FieldUpdatedAt,
					monitorsystemonterminal.FieldDate,
					sql.As(sql.Sum(monitorsystemonterminal.FieldOnTerminal), monitorsystemonterminal.FieldOnTerminal),
					sql.As(sql.Sum(monitorsystemonterminal.FieldOnTerminalDailyDelta), monitorsystemonterminal.FieldOnTerminalDailyDelta),
				).
					GroupBy(monitorsystemonterminal.FieldDate)
			}).
			Select().
			Scan(c, &allMonitorSystemOnTerminal)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.TerminalDailyStats = allMonitorSystemOnTerminal

		// 查询今天
		var terminalTodayStats []*ent.MonitorSystemOnTerminal
		err = global.GvaEntDb.MonitorSystemOnTerminal.Query().
			Where(monitorsystemonterminal.Date(day)).
			Modify(func(s *sql.Selector) {
				s.Select(
					monitorsystemonterminal.FieldDate,
					sql.As(sql.Sum(monitorsystemonterminal.FieldOnTerminal), monitorsystemonterminal.FieldOnTerminal),
					sql.As(sql.Sum(monitorsystemonterminal.FieldOnTerminalDailyDelta), monitorsystemonterminal.FieldOnTerminalDailyDelta),
				)
			}).
			Scan(c, &terminalTodayStats)
		if err == nil && len(terminalTodayStats) > 0 {
			pageData.TerminalTodayStats = terminalTodayStats[0]
		}
	}

	// 监控中心 负载监控 网络连接数总转发包数/网络负载
	if !needAggregate {
		allRateStat, err := global.GvaEntDb.MonitorSystemRateStat.Query().
			WhereIf(requestParams.CurrentAccountID > 0, monitorsystemratestat.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(monitorsystemratestat.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.RateDailyStats = allRateStat.Items

		// 分页信息
		pageData.Total = allRateStat.Total

		// 查询今天
		rateTodayStats, err := global.GvaEntDb.MonitorSystemRateStat.Query().
			WhereIf(requestParams.CurrentAccountID > 0, monitorsystemratestat.AccountIDEQ(requestParams.CurrentAccountID)).
			Where(monitorsystemratestat.Date(day)).
			First(c)
		if err == nil {
			pageData.RateTodayStats = rateTodayStats
		}
	} else {
		// 获取总数
		dates, err := global.GvaEntDb.MonitorSystemRateStat.Query().
			Unique(false).
			Select(monitorsystemratestat.FieldDate).
			GroupBy(monitorsystemratestat.FieldDate).
			Strings(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 查询当前页数据
		var allMonitorSystemRateStat []*ent.MonitorSystemRateStat
		err = global.GvaEntDb.MonitorSystemRateStat.Query().
			Order(ent.Desc(monitorsystemratestat.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					// sql.As(sql.Min(monitorsystemratestat.FieldCreatedAt), monitorsystemratestat.FieldCreatedAt),
					// sql.As(sql.Max(monitorsystemratestat.FieldUpdatedAt), monitorsystemratestat.FieldUpdatedAt),
					monitorsystemratestat.FieldID,
					monitorsystemratestat.FieldCreatedAt,
					monitorsystemratestat.FieldUpdatedAt,
					monitorsystemratestat.FieldDate,
					sql.As(sql.Sum(monitorsystemratestat.FieldRxPackages), monitorsystemratestat.FieldRxPackages),
					sql.As(sql.Sum(monitorsystemratestat.FieldTxPackages), monitorsystemratestat.FieldTxPackages),
					sql.As(sql.Sum(monitorsystemratestat.FieldTotalPackages), monitorsystemratestat.FieldTotalPackages),
					sql.As(sql.Sum(monitorsystemratestat.FieldTotalPackagesDailyDelta), monitorsystemratestat.FieldTotalPackagesDailyDelta),
					sql.As(sql.Sum(monitorsystemratestat.FieldMaxUpload), monitorsystemratestat.FieldMaxUpload),
					sql.As(sql.Sum(monitorsystemratestat.FieldMaxDownload), monitorsystemratestat.FieldMaxDownload),
				).
					GroupBy(monitorsystemratestat.FieldDate)
			}).
			Select().
			Scan(c, &allMonitorSystemRateStat)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.RateDailyStats = allMonitorSystemRateStat

		// 分页信息
		pageData.Total = int64(len(dates))

		// 查询今天
		var rateTodayStats []*ent.MonitorSystemRateStat
		err = global.GvaEntDb.MonitorSystemRateStat.Query().
			Where(monitorsystemratestat.Date(day)).
			Modify(func(s *sql.Selector) {
				s.Select(
					monitorsystemratestat.FieldDate,
					sql.As(sql.Sum(monitorsystemratestat.FieldRxPackages), monitorsystemratestat.FieldRxPackages),
					sql.As(sql.Sum(monitorsystemratestat.FieldTxPackages), monitorsystemratestat.FieldTxPackages),
					sql.As(sql.Sum(monitorsystemratestat.FieldTotalPackages), monitorsystemratestat.FieldTotalPackages),
					sql.As(sql.Sum(monitorsystemratestat.FieldTotalPackagesDailyDelta), monitorsystemratestat.FieldTotalPackagesDailyDelta),
					sql.As(sql.Sum(monitorsystemratestat.FieldMaxUpload), monitorsystemratestat.FieldMaxUpload),
					sql.As(sql.Sum(monitorsystemratestat.FieldMaxDownload), monitorsystemratestat.FieldMaxDownload),
				)
			}).
			Scan(c, &rateTodayStats)
		if err == nil && len(rateTodayStats) > 0 {
			pageData.RateTodayStats = rateTodayStats[0]
		}
	}

	// 查询出最新更新时间
	firstLastDate, err := global.GvaEntDb.MonitorSystemRateStat.Query().
		WhereIf(requestParams.CurrentAccountID > 0, monitorsystemratestat.AccountIDEQ(requestParams.CurrentAccountID)).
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
