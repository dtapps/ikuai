package smartdns

import (
	"context"
	"fmt"
	"net/http"
)

// 每小时查询次数
type HourlyQueryCount struct {
	HourlyQueryCount []struct {
		Hour       string `json:"hour"`
		QueryCount int64  `json:"query_count"`
	} `json:"hourly_query_count"`
	QueryTimestamp int64 `json:"query_timestamp"`
}

// 每小时查询次数
// /dashboard
func (c *SmartDNSClient) GetHourlyQueryCount(ctx context.Context) (*HourlyQueryCount, error) {
	result := &HourlyQueryCount{}
	// 发送请求
	resp, err := c.R().
		SetResult(result).
		SetContext(ctx).
		Get("api/stats/hourly-query-count")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return result, fmt.Errorf("api status failed: %v", resp.Status())
	}
	return result, nil
}

type DailyQueryCountItem struct {
	Day        string `json:"day"`
	QueryCount int64  `json:"query_count"`
}

// 每日查询次数
type DailyQueryCount struct {
	DailyQueryCount []DailyQueryCountItem `json:"daily_query_count"`
	QueryTimestamp  int64                 `json:"query_timestamp"`
}

// 每日查询次数
// /dashboard
func (c *SmartDNSClient) GetDailyQueryCount(ctx context.Context) (*DailyQueryCount, error) {
	result := &DailyQueryCount{}
	// 发送请求
	resp, err := c.R().
		SetResult(result).
		SetContext(ctx).
		Get("api/stats/daily-query-count")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return result, fmt.Errorf("api status failed: %v", resp.Status())
	}
	return result, nil
}

type ClientTopListItem struct {
	ClientIP       string `json:"client_ip"`
	QueryCount     int64  `json:"query_count"`
	TimestampStart int64  `json:"timestamp_start"`
	TimestampEnd   int64  `json:"timestamp_end"`
}

// 最多查询客户端
type ClientTopList struct {
	ClientTopList []ClientTopListItem `json:"client_top_list"`
}

// 最多查询客户端
// /dashboard
func (c *SmartDNSClient) GetClientTopList(ctx context.Context) (*ClientTopList, error) {
	result := &ClientTopList{}
	// 发送请求
	resp, err := c.R().
		SetResult(result).
		SetContext(ctx).
		Get("api/stats/top/client")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return result, fmt.Errorf("api status failed: %v", resp.Status())
	}
	return result, nil
}

type DomainTopListItem struct {
	Domain         string `json:"domain"`
	QueryCount     int64  `json:"query_count"`
	TimestampStart int64  `json:"timestamp_start"`
	TimestampEnd   int64  `json:"timestamp_end"`
}

// 最多查询域名
type DomainTopList struct {
	DomainTopList []DomainTopListItem `json:"domain_top_list"`
}

// 最多查询域名
// /dashboard
func (c *SmartDNSClient) GetDomainTopList(ctx context.Context) (*DomainTopList, error) {
	result := &DomainTopList{}
	// 发送请求
	resp, err := c.R().
		SetResult(result).
		SetContext(ctx).
		Get("api/stats/top/domain")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return result, fmt.Errorf("api status failed: %v", resp.Status())
	}
	return result, nil
}
