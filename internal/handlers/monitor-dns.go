package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/account"
	"ikuai/internal/ent/dnsdnscache"
	"ikuai/internal/ent/dnsdnscachetotal"
	"ikuai/internal/global"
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
		CommonPageResponse: types.CommonPageResponse[any, any]{}, // 分页
		UpdateTime:         time.Time{},                          // 更新时间
		Accounts:           []*ent.Account{},                     // 账号列表
		CurrentAccountID:   requestParams.CurrentAccountID,       // 当前选中的账号ID
		DnsTotal:           &ent.DnsDnsCacheTotal{},              // DNS 缓存总统计
		DnsLogs:            []*ent.DnsDnsCache{},                 // DNS 缓存日志列表
	}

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

	// 网络配置 DNS服务 每日请求次数
	var allDnsDnsCache []*ent.DnsDnsCache
	if !needAggregate {
		allDnsLog, err := global.GvaEntDb.DnsDnsCache.Query().
			Where(dnsdnscache.AccountID(requestParams.CurrentAccountID)).
			Order(ent.Desc(dnsdnscache.FieldDate)).
			Paginate(c, requestParams.Page, requestParams.PageSize)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		allDnsDnsCache = allDnsLog.Items

		// 分页信息
		pageData.Page = allDnsLog.Page
		pageData.PageSize = allDnsLog.Size
		pageData.Total = allDnsLog.Total
	} else {
		// 获取总数
		dates, err := global.GvaEntDb.DnsDnsCache.Query().
			Unique(false).
			Select(dnsdnscache.FieldDate).
			GroupBy(dnsdnscache.FieldDate).
			Strings(c)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 查询当前页数据
		err = global.GvaEntDb.DnsDnsCache.Query().
			Order(ent.Desc(dnsdnscache.FieldDate)).
			Offset(int((requestParams.Page-1)*requestParams.PageSize)).
			Limit(int(requestParams.PageSize)).
			Modify(func(s *sql.Selector) {
				s.Select(
					dnsdnscache.FieldID,
					dnsdnscache.FieldCreatedAt,
					dnsdnscache.FieldUpdatedAt,
					dnsdnscache.FieldDate,
					sql.As(sql.Sum(dnsdnscache.FieldHit), dnsdnscache.FieldHit),
					sql.As(sql.Sum(dnsdnscache.FieldHitAPIValue), dnsdnscache.FieldHitAPIValue),
					sql.As(sql.Sum(dnsdnscache.FieldHitDailyDelta), dnsdnscache.FieldHitDailyDelta),
					sql.As(sql.Sum(dnsdnscache.FieldMiss), dnsdnscache.FieldMiss),
					sql.As(sql.Sum(dnsdnscache.FieldMissAPIValue), dnsdnscache.FieldMissAPIValue),
					sql.As(sql.Sum(dnsdnscache.FieldMissDailyDelta), dnsdnscache.FieldMissDailyDelta),
					sql.As(sql.Sum(dnsdnscache.FieldRequest), dnsdnscache.FieldRequest),
					sql.As(sql.Sum(dnsdnscache.FieldRequestAPIValue), dnsdnscache.FieldRequestAPIValue),
					sql.As(sql.Sum(dnsdnscache.FieldRequestDailyDelta), dnsdnscache.FieldRequestDailyDelta),
				).GroupBy(dnsdnscache.FieldDate)
			}).
			Select().
			Scan(c, &allDnsDnsCache)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		// 分页信息
		pageData.Page = requestParams.Page
		pageData.PageSize = requestParams.PageSize
		pageData.Total = int64(len(dates))
	}

	pageData.DnsLogs = allDnsDnsCache

	// 网络配置 DNS服务 累计请求次数
	allTotal, err := global.GvaEntDb.DnsDnsCacheTotal.Query().
		WhereIf(requestParams.CurrentAccountID > 0, dnsdnscachetotal.AccountID(requestParams.CurrentAccountID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	for _, total := range allTotal {
		pageData.DnsTotal.Hit += total.Hit
		pageData.DnsTotal.Miss += total.Miss
		pageData.DnsTotal.Request += total.Request
	}

	// 查询出最新更新时间
	firstLastDate, err := global.GvaEntDb.DnsDnsCache.Query().
		WhereIf(requestParams.CurrentAccountID > 0, dnsdnscache.AccountID(requestParams.CurrentAccountID)).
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
