package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaiaccount"
	"ikuai/internal/ent/ikuaidnsdnscache"
	"ikuai/internal/ent/ikuaidnsdnscachetotal"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/gin-gonic/gin"
)

// MonitorDNS 系统 DNS 审计
func MonitorDNS(c *gin.Context) {
	// 请求参数
	var requestParams types.MonitorDNSRequest
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 准备页面数据
	pageData := types.MonitorDNSResponse{
		CommonPageResponse: types.CommonPageResponse[any, any]{
			Page:     requestParams.Page,
			PageSize: requestParams.PageSize,
			Total:    0,
		}, // 分页
		UpdateTime:         time.Time{},                    // 更新时间
		Accounts:           []*ent.IkuaiAccount{},          // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID, // 当前选中的账号ID
		TotalDnsQueryStats: &ent.IkuaiDnsDnsCacheTotal{},   // 网络配置 DNS服务 累计请求次数
		TodayDnsQueryStats: &ent.IkuaiDnsDnsCacheTotal{},   // 网络配置 DNS服务 今天请求次数
		DailyDnsQueryStats: []*ent.IkuaiDnsDnsCache{},      // 网络配置 DNS服务 每日请求次数
	}

	// 查询账号列表
	allAccount, err := handlerDb.IkuaiAccount.Query().
		Order(ent.Asc(ikuaiaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	pageData.Accounts = allAccount

	// 是否需要聚合逻辑 (只有在未指定账号且存在多个账号时才需要 SUM)
	needAggregate := requestParams.CurrentAccountID == 0 && len(pageData.Accounts) > 1

	// 网络配置 DNS服务 每日请求次数
	if !needAggregate {
		allDnsLog, err := handlerDb.IkuaiDnsDnsCache.Query().
			WhereIf(requestParams.CurrentAccountID > 0, ikuaidnsdnscache.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(ikuaidnsdnscache.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DailyDnsQueryStats = allDnsLog.Items

		// 分页信息
		pageData.Total = allDnsLog.Total
	} else {
		// 获取总数
		dates, err := handlerDb.IkuaiDnsDnsCache.Query().
			Unique(false).
			Select(ikuaidnsdnscache.FieldDate).
			GroupBy(ikuaidnsdnscache.FieldDate).
			Strings(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 查询当前页数据
		var allDnsDnsCache []*ent.IkuaiDnsDnsCache
		err = handlerDb.IkuaiDnsDnsCache.Query().
			Order(ent.Desc(ikuaidnsdnscache.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					ikuaidnsdnscache.FieldID,
					ikuaidnsdnscache.FieldCreatedAt,
					ikuaidnsdnscache.FieldUpdatedAt,
					ikuaidnsdnscache.FieldDate,
					sql.As(sql.Sum(ikuaidnsdnscache.FieldHit), ikuaidnsdnscache.FieldHit),
					sql.As(sql.Sum(ikuaidnsdnscache.FieldHitDailyDelta), ikuaidnsdnscache.FieldHitDailyDelta),
					sql.As(sql.Sum(ikuaidnsdnscache.FieldMiss), ikuaidnsdnscache.FieldMiss),
					sql.As(sql.Sum(ikuaidnsdnscache.FieldMissDailyDelta), ikuaidnsdnscache.FieldMissDailyDelta),
					sql.As(sql.Sum(ikuaidnsdnscache.FieldRequest), ikuaidnsdnscache.FieldRequest),
					sql.As(sql.Sum(ikuaidnsdnscache.FieldRequestDailyDelta), ikuaidnsdnscache.FieldRequestDailyDelta),
				).
					GroupBy(ikuaidnsdnscache.FieldDate)
			}).
			Select().
			Scan(c, &allDnsDnsCache)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		pageData.DailyDnsQueryStats = allDnsDnsCache

		// 分页信息
		pageData.Total = int64(len(dates))
	}

	// 网络配置 DNS服务 累计请求次数
	var totals []*ent.IkuaiDnsDnsCacheTotal
	err = handlerDb.IkuaiDnsDnsCacheTotal.Query().
		WhereIf(requestParams.CurrentAccountID > 0, ikuaidnsdnscachetotal.AccountIDEQ(requestParams.CurrentAccountID)).
		Modify(func(s *sql.Selector) {
			s.Select(
				sql.As(sql.Sum(ikuaidnsdnscachetotal.FieldHit), ikuaidnsdnscachetotal.FieldHit),
				sql.As(sql.Sum(ikuaidnsdnscachetotal.FieldHitAPIValue), ikuaidnsdnscachetotal.FieldHitAPIValue),
				sql.As(sql.Sum(ikuaidnsdnscachetotal.FieldMiss), ikuaidnsdnscachetotal.FieldMiss),
				sql.As(sql.Sum(ikuaidnsdnscachetotal.FieldMissAPIValue), ikuaidnsdnscachetotal.FieldMissAPIValue),
				sql.As(sql.Sum(ikuaidnsdnscachetotal.FieldRequest), ikuaidnsdnscachetotal.FieldRequest),
				sql.As(sql.Sum(ikuaidnsdnscachetotal.FieldRequestAPIValue), ikuaidnsdnscachetotal.FieldRequestAPIValue),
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
	firstLastDate, err := handlerDb.IkuaiDnsDnsCache.Query().
		WhereIf(requestParams.CurrentAccountID > 0, ikuaidnsdnscache.AccountIDEQ(requestParams.CurrentAccountID)).
		Order(ent.Desc(ikuaidnsdnscache.FieldUpdatedAt)).
		Select(ikuaidnsdnscache.FieldUpdatedAt).
		First(c)
	if err == nil {
		pageData.UpdateTime = firstLastDate.UpdatedAt
	}

	// 渲染模板
	renderHTMLWithMenu(
		c,
		filepath.Join("pages", "monitor-dns.html"),
		types.BasePageData[types.MonitorDNSResponse]{
			Title: "爱快 DNS 审计",
			Data:  pageData,
		},
		"monitor-dns",
	)
}
