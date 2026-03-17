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

	"github.com/gin-gonic/gin"
)

// MonitorDNS 监控 - 爱快 DNS 审计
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

	var err error

	// 查询账号列表
	pageData.Accounts, err = global.GvaEntDb.Account.Query().
		Order(ent.Asc(account.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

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

	// 网络配置 DNS服务 每日请求次数
	allDnsLog, err := global.GvaEntDb.DnsDnsCache.Query().
		WhereIf(requestParams.CurrentAccountID > 0, dnsdnscache.AccountID(requestParams.CurrentAccountID)).
		Order(ent.Desc(dnsdnscache.FieldDate)).
		Paginate(c, requestParams.Page, requestParams.PageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	for _, item := range allDnsLog.Items {
		pageData.DnsLogs = append(pageData.DnsLogs, item)
	}

	// 分页信息
	pageData.Page = allDnsLog.Page
	pageData.PageSize = allDnsLog.Size
	pageData.Total = allDnsLog.Total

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
