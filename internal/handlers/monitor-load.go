package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/account"
	"ikuai/internal/ent/monitorsystemload"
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
		UpdateTime:       time.Time{},                    // 更新时间
		Accounts:         []*ent.Account{},               // 账号列表
		CurrentAccountID: requestParams.CurrentAccountID, // 当前选中的账号ID
		LoadTodayStats:   &ent.MonitorSystemLoad{},       // 监控中心 负载监控 总转发包数/网络负载/网络连接数/在线终端 今天
		LoadDailyStats:   []*ent.MonitorSystemLoad{},     // 监控中心 负载监控 总转发包数/网络负载/网络连接数/在线终端 每日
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

	// 监控中心 负载监控
	if !needAggregate {
		allLoadStats, err := global.GvaEntDb.MonitorSystemLoad.Query().
			WhereIf(requestParams.CurrentAccountID > 0, monitorsystemload.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(monitorsystemload.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.LoadDailyStats = allLoadStats.Items

		// 分页信息
		pageData.Total = allLoadStats.Total

		// 查询今天
		todayLoadStats, err := global.GvaEntDb.MonitorSystemLoad.Query().
			WhereIf(requestParams.CurrentAccountID > 0, monitorsystemload.AccountIDEQ(requestParams.CurrentAccountID)).
			Where(monitorsystemload.Date(day)).
			First(c)
		if err == nil {
			pageData.LoadTodayStats = todayLoadStats
		}
	} else {
		// 获取总数
		dates, err := global.GvaEntDb.MonitorSystemLoad.Query().
			Unique(false).
			Select(monitorsystemload.FieldDate).
			GroupBy(monitorsystemload.FieldDate).
			Strings(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 查询当前页数据
		var allMonitorSystemLoad []*ent.MonitorSystemLoad
		err = global.GvaEntDb.MonitorSystemLoad.Query().
			Order(ent.Desc(monitorsystemload.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					// sql.As(sql.Min(monitorsystemload.FieldCreatedAt), monitorsystemload.FieldCreatedAt),
					// sql.As(sql.Max(monitorsystemload.FieldUpdatedAt), monitorsystemload.FieldUpdatedAt),
					monitorsystemload.FieldID,
					monitorsystemload.FieldCreatedAt,
					monitorsystemload.FieldUpdatedAt,
					monitorsystemload.FieldDate,
					sql.As(sql.Sum(monitorsystemload.FieldRxPackages), monitorsystemload.FieldRxPackages),
					sql.As(sql.Sum(monitorsystemload.FieldTxPackages), monitorsystemload.FieldTxPackages),
					sql.As(sql.Sum(monitorsystemload.FieldTotalPackages), monitorsystemload.FieldTotalPackages),
					sql.As(sql.Sum(monitorsystemload.FieldTotalPackagesDailyDelta), monitorsystemload.FieldTotalPackagesDailyDelta),
					sql.As(sql.Sum(monitorsystemload.FieldMaxUpload), monitorsystemload.FieldMaxUpload),
					sql.As(sql.Sum(monitorsystemload.FieldMaxDownload), monitorsystemload.FieldMaxDownload),
					sql.As(sql.Sum(monitorsystemload.FieldConnNum), monitorsystemload.FieldConnNum),
					sql.As(sql.Sum(monitorsystemload.FieldConnNumDailyDelta), monitorsystemload.FieldConnNumDailyDelta),
					sql.As(sql.Sum(monitorsystemload.FieldOnTerminal), monitorsystemload.FieldOnTerminal),
					sql.As(sql.Sum(monitorsystemload.FieldOnTerminalDailyDelta), monitorsystemload.FieldOnTerminalDailyDelta),
				).
					GroupBy(monitorsystemload.FieldDate)
			}).
			Select().
			Scan(c, &allMonitorSystemLoad)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.LoadDailyStats = allMonitorSystemLoad

		// 分页信息
		pageData.Total = int64(len(dates))

		// 查询今天
		var todayMonitorSystemLoad []*ent.MonitorSystemLoad
		err = global.GvaEntDb.MonitorSystemLoad.Query().
			Where(monitorsystemload.Date(day)).
			Modify(func(s *sql.Selector) {
				s.Select(
					monitorsystemload.FieldDate,
					sql.As(sql.Sum(monitorsystemload.FieldRxPackages), monitorsystemload.FieldRxPackages),
					sql.As(sql.Sum(monitorsystemload.FieldTxPackages), monitorsystemload.FieldTxPackages),
					sql.As(sql.Sum(monitorsystemload.FieldTotalPackages), monitorsystemload.FieldTotalPackages),
					sql.As(sql.Sum(monitorsystemload.FieldTotalPackagesDailyDelta), monitorsystemload.FieldTotalPackagesDailyDelta),
					sql.As(sql.Sum(monitorsystemload.FieldMaxUpload), monitorsystemload.FieldMaxUpload),
					sql.As(sql.Sum(monitorsystemload.FieldMaxDownload), monitorsystemload.FieldMaxDownload),
					sql.As(sql.Sum(monitorsystemload.FieldConnNum), monitorsystemload.FieldConnNum),
					sql.As(sql.Sum(monitorsystemload.FieldConnNumDailyDelta), monitorsystemload.FieldConnNumDailyDelta),
					sql.As(sql.Sum(monitorsystemload.FieldOnTerminal), monitorsystemload.FieldOnTerminal),
					sql.As(sql.Sum(monitorsystemload.FieldOnTerminalDailyDelta), monitorsystemload.FieldOnTerminalDailyDelta),
				)
			}).
			Scan(c, &todayMonitorSystemLoad)
		if err == nil && len(todayMonitorSystemLoad) > 0 {
			pageData.LoadTodayStats = todayMonitorSystemLoad[0]
		}
	}

	// 查询出最新更新时间
	firstLastDate, err := global.GvaEntDb.MonitorSystemLoad.Query().
		WhereIf(requestParams.CurrentAccountID > 0, monitorsystemload.AccountIDEQ(requestParams.CurrentAccountID)).
		Order(ent.Desc(monitorsystemload.FieldUpdatedAt)).
		Select(monitorsystemload.FieldUpdatedAt).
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
