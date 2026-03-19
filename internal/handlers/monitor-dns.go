package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/account"
	"ikuai/internal/ent/dnsdnscache"
	"ikuai/internal/ent/dnsdnscachetotal"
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
		}, // 分页
		UpdateTime:         time.Time{},                    // 更新时间
		Accounts:           []*ent.Account{},               // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID, // 当前选中的账号ID
		TotalDnsQueryStats: &ent.DnsDnsCacheTotal{},        // 网络配置 DNS服务 累计请求次数
		TodayDnsQueryStats: &ent.DnsDnsCacheTotal{},        // 网络配置 DNS服务 今天请求次数
		DailyDnsQueryStats: []*ent.DnsDnsCache{},           // 网络配置 DNS服务 每日请求次数
	}

	// 查询账号列表
	allAccount, err := handlerDb.Account.Query().
		Order(ent.Asc(account.FieldID)).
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
		allDnsLog, err := handlerDb.DnsDnsCache.Query().
			WhereIf(requestParams.CurrentAccountID > 0, dnsdnscache.AccountIDEQ(requestParams.CurrentAccountID)).
			Order(ent.Desc(dnsdnscache.FieldDate)).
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
		dates, err := handlerDb.DnsDnsCache.Query().
			Unique(false).
			Select(dnsdnscache.FieldDate).
			GroupBy(dnsdnscache.FieldDate).
			Strings(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 查询当前页数据
		var allDnsDnsCache []*ent.DnsDnsCache
		err = handlerDb.DnsDnsCache.Query().
			Order(ent.Desc(dnsdnscache.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					// sql.As(sql.Min(dnsdnscache.FieldCreatedAt), dnsdnscache.FieldCreatedAt),
					// sql.As(sql.Max(dnsdnscache.FieldUpdatedAt), dnsdnscache.FieldUpdatedAt),
					dnsdnscache.FieldID,
					dnsdnscache.FieldCreatedAt,
					dnsdnscache.FieldUpdatedAt,
					dnsdnscache.FieldDate,
					sql.As(sql.Sum(dnsdnscache.FieldHit), dnsdnscache.FieldHit),
					sql.As(sql.Sum(dnsdnscache.FieldHitDailyDelta), dnsdnscache.FieldHitDailyDelta),
					sql.As(sql.Sum(dnsdnscache.FieldMiss), dnsdnscache.FieldMiss),
					sql.As(sql.Sum(dnsdnscache.FieldMissDailyDelta), dnsdnscache.FieldMissDailyDelta),
					sql.As(sql.Sum(dnsdnscache.FieldRequest), dnsdnscache.FieldRequest),
					sql.As(sql.Sum(dnsdnscache.FieldRequestDailyDelta), dnsdnscache.FieldRequestDailyDelta),
				).
					GroupBy(dnsdnscache.FieldDate)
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
	var totals []*ent.DnsDnsCacheTotal
	err = handlerDb.DnsDnsCacheTotal.Query().
		WhereIf(requestParams.CurrentAccountID > 0, dnsdnscachetotal.AccountIDEQ(requestParams.CurrentAccountID)).
		Modify(func(s *sql.Selector) {
			s.Select(
				sql.As(sql.Sum(dnsdnscachetotal.FieldHit), dnsdnscachetotal.FieldHit),
				sql.As(sql.Sum(dnsdnscachetotal.FieldHitAPIValue), dnsdnscachetotal.FieldHitAPIValue),
				sql.As(sql.Sum(dnsdnscachetotal.FieldMiss), dnsdnscachetotal.FieldMiss),
				sql.As(sql.Sum(dnsdnscachetotal.FieldMissAPIValue), dnsdnscachetotal.FieldMissAPIValue),
				sql.As(sql.Sum(dnsdnscachetotal.FieldRequest), dnsdnscachetotal.FieldRequest),
				sql.As(sql.Sum(dnsdnscachetotal.FieldRequestAPIValue), dnsdnscachetotal.FieldRequestAPIValue),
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
	firstLastDate, err := handlerDb.DnsDnsCache.Query().
		WhereIf(requestParams.CurrentAccountID > 0, dnsdnscache.AccountIDEQ(requestParams.CurrentAccountID)).
		Order(ent.Desc(dnsdnscache.FieldUpdatedAt)).
		Select(dnsdnscache.FieldUpdatedAt).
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
