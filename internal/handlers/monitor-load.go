package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaiaccount"
	"ikuai/internal/ent/ikuaimonitorsystemload"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"log/slog"
	"net/http"
	"path/filepath"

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

	// 是否为HX请求
	isHXRequest := c.GetHeader("HX-Request") == "true"

	// 准备页面数据
	pageData := types.MonitorLoadResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
			Total:    0,
		}, // 分页
		Accounts:             []*ent.IkuaiAccount{},           // 账号列表
		CurrentAccountID:     requestParams.CurrentAccountID,  // 当前选中的账号ID
		TodaySystemLoadStats: &ent.IkuaiMonitorSystemLoad{},   // 监控中心 负载监控 总转发包数/网络负载/网络连接数/在线终端 今天
		DailySystemLoadStats: []*ent.IkuaiMonitorSystemLoad{}, // 监控中心 负载监控 总转发包数/网络负载/网络连接数/在线终端 每日
	}

	// 查询账号列表或账号总数
	if !isHXRequest {
		allAccount, err := handlerDb.IkuaiAccount.Query().
			Order(ent.Asc(ikuaiaccount.FieldID)).
			All(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.Accounts = allAccount
		pageData.AccountCount = int64(len(allAccount))
	} else {
		accountCount, _ := handlerDb.IkuaiAccount.Query().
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

	// 查询今天
	todayDate := gotime.Current().StartOfDay().Time
	if !needAggregate {
		today, err := handlerDb.IkuaiMonitorSystemLoad.Query().
			WhereIf(requestParams.CurrentAccountID > 0, ikuaimonitorsystemload.AccountIDEQ(requestParams.CurrentAccountID)).
			Where(ikuaimonitorsystemload.Date(todayDate)).
			First(c)
		if err == nil {
			pageData.TodaySystemLoadStats = today
		}
	} else {
		var todays []*ent.IkuaiMonitorSystemLoad
		err := handlerDb.IkuaiMonitorSystemLoad.Query().
			Where(ikuaimonitorsystemload.Date(todayDate)).
			Modify(func(s *sql.Selector) {
				s.Select(
					ikuaimonitorsystemload.FieldDate,
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldRxPackages), ikuaimonitorsystemload.FieldRxPackages),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldTxPackages), ikuaimonitorsystemload.FieldTxPackages),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldTotalPackages), ikuaimonitorsystemload.FieldTotalPackages),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldTotalPackagesDailyDelta), ikuaimonitorsystemload.FieldTotalPackagesDailyDelta),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldMaxUpload), ikuaimonitorsystemload.FieldMaxUpload),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldMaxDownload), ikuaimonitorsystemload.FieldMaxDownload),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldConnNum), ikuaimonitorsystemload.FieldConnNum),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldConnNumDailyDelta), ikuaimonitorsystemload.FieldConnNumDailyDelta),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldOnTerminal), ikuaimonitorsystemload.FieldOnTerminal),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldOnTerminalDailyDelta), ikuaimonitorsystemload.FieldOnTerminalDailyDelta),
				)
			}).
			Scan(c, &todays)
		if err == nil && len(todays) > 0 {
			pageData.TodaySystemLoadStats = todays[0]
		}
	}

	// 监控中心 负载监控
	if !needAggregate {
		lists, err := handlerDb.IkuaiMonitorSystemLoad.Query().
			WhereIf(requestParams.CurrentAccountID > 0, ikuaimonitorsystemload.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(ikuaimonitorsystemload.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DailySystemLoadStats = lists.Items

		// 分页信息
		pageData.Total = lists.Total
	} else {
		// 获取总数
		dates, err := handlerDb.IkuaiMonitorSystemLoad.Query().
			Unique(false).
			Select(ikuaimonitorsystemload.FieldDate).
			GroupBy(ikuaimonitorsystemload.FieldDate).
			Strings(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 查询当前页数据
		var lists []*ent.IkuaiMonitorSystemLoad
		err = handlerDb.IkuaiMonitorSystemLoad.Query().
			Order(ent.Desc(ikuaimonitorsystemload.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					ikuaimonitorsystemload.FieldID,
					ikuaimonitorsystemload.FieldCreatedAt,
					ikuaimonitorsystemload.FieldUpdatedAt,
					ikuaimonitorsystemload.FieldDate,
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldRxPackages), ikuaimonitorsystemload.FieldRxPackages),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldTxPackages), ikuaimonitorsystemload.FieldTxPackages),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldTotalPackages), ikuaimonitorsystemload.FieldTotalPackages),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldTotalPackagesDailyDelta), ikuaimonitorsystemload.FieldTotalPackagesDailyDelta),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldMaxUpload), ikuaimonitorsystemload.FieldMaxUpload),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldMaxDownload), ikuaimonitorsystemload.FieldMaxDownload),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldConnNum), ikuaimonitorsystemload.FieldConnNum),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldConnNumDailyDelta), ikuaimonitorsystemload.FieldConnNumDailyDelta),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldOnTerminal), ikuaimonitorsystemload.FieldOnTerminal),
					sql.As(sql.Sum(ikuaimonitorsystemload.FieldOnTerminalDailyDelta), ikuaimonitorsystemload.FieldOnTerminalDailyDelta),
				).
					GroupBy(ikuaimonitorsystemload.FieldDate)
			}).
			Select().
			Scan(c, &lists)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DailySystemLoadStats = lists

		// 分页信息
		pageData.Total = int64(len(dates))
	}

	// 渲染模板
	renderHTMLWithMenuAndHXRequest(
		c,
		filepath.Join("pages", "monitor-load.html"),
		filepath.Join("fragments", "monitor-load-table.html"),
		types.BasePageData[types.MonitorLoadResponse]{
			Title: "系统负载监控",
			Data:  pageData,
		},
		"monitor-load",
	)
}
