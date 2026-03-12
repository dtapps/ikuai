package smartdns

import (
	"context"
	"fmt"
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
func (c *SmartDNSClient) GetHourlyQueryCount(ctx context.Context) (result *HourlyQueryCount, err error) {
	// 发送请求
	_, err = c.R().
		SetResult(&result).
		SetContext(ctx).
		Get("api/stats/hourly-query-count")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	return result, nil
}

// 每日查询次数
type DailyQueryCount struct {
	DailyQueryCount []struct {
		Day        string `json:"day"`
		QueryCount int64  `json:"query_count"`
	} `json:"daily_query_count"`
	QueryTimestamp int64 `json:"query_timestamp"`
}

// 每日查询次数
// /dashboard
func (c *SmartDNSClient) GetDailyQueryCount(ctx context.Context) (result *DailyQueryCount, err error) {
	// 发送请求
	_, err = c.R().
		SetResult(&result).
		SetContext(ctx).
		Get("api/stats/daily-query-count")
	if err != nil {
		return nil, fmt.Errorf("get api failed: %v", err)
	}
	return result, nil
}
