package adguardhome

import (
	"context"
	"fmt"
	"net/http"
)

// 仪表盘
type ControlStats struct {
	TimeUnits             string             `json:"time_units"`              // 时间单位
	TopClients            []map[string]int64 `json:"top_clients"`             // 客户端排行
	TopQueriedDomains     []map[string]int64 `json:"top_queried_domains"`     // 请求域名排行
	TopBlockedDomains     []map[string]int64 `json:"top_blocked_domains"`     // 被拦截域名排行
	TopUpstreamsResponses []map[string]int64 `json:"top_upstreams_responses"` // 经常请求的上游服务器

	DNSQueries           []int64 `json:"dns_queries"`           // 90天 DNS 查询
	BlockedFiltering     []int64 `json:"blocked_filtering"`     // 90天 已被过滤器拦截
	ReplacedSafebrowsing []int64 `json:"replaced_safebrowsing"` // 90天 被拦截的恶意/钓鱼网站
	ReplacedParental     []int64 `json:"replaced_parental"`     // 90天 被拦截的成人网站

	NumDNSQueries           int64   `json:"num_dns_queries,omitempty"`           // 90天 DNS 查询
	NumBlockedFiltering     int64   `json:"num_blocked_filtering,omitempty"`     // 90天 已被过滤器拦截
	NumReplacedSafebrowsing int64   `json:"num_replaced_safebrowsing,omitempty"` // 90天 被拦截的恶意/钓鱼网站
	NumReplacedSafesearch   int64   `json:"num_replaced_safesearch,omitempty"`   // 90天 被拦截的搜索esearch"`
	NumReplacedParental     int64   `json:"num_replaced_parental,omitempty"`     // 90天 被拦截的成人网站
	AvgProcessingTime       float64 `json:"avg_processing_time,omitempty"`       // 平均处理时间
}

// 仪表盘
// /control/stats
func (c *AdGuardHomeClient) GetControlStats(ctx context.Context) (*ControlStats, error) {
	result := &ControlStats{}
	// 发送请求
	resp, err := c.R().
		SetResult(result).
		SetContext(ctx).
		Get("control/stats")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return result, fmt.Errorf("api status failed: %v", resp.Status())
	}
	return result, nil
}
