package core

import (
	"cmp"
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"

	"github.com/spf13/cast"
)

func SyncDnsDnsCacheTotalItem(ctx context.Context, account *ent.Account, item ikuai.DNSCacheItem) error {

	// 日期
	day := cast.ToString(item.Date)

	if day != "" || day != "0" {
		return nil
	}

	currHit := item.Hit
	currMiss := item.Miss
	currRequest := item.Request

	// 查询
	first, err := account.QueryDNSDNSCacheTotals().
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建
		err = global.GvaEntDb.DnsDnsCacheTotal.Create().
			SetAccountID(account.ID).
			SetHit(currHit).
			SetHitAPIValue(currHit).
			SetMiss(currMiss).
			SetMissAPIValue(currMiss).
			SetRequest(currRequest).
			SetRequestAPIValue(currRequest).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {

		// 计算增量
		deltaHit := int64(0)
		if currHit < first.HitAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaHit = currHit
		} else {
			// 正常增量
			deltaHit = currHit - first.HitAPIValue
		}
		newHit := first.Hit + deltaHit

		deltaMiss := int64(0)
		if currMiss < first.MissAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaMiss = currMiss
		} else {
			// 正常增量
			deltaMiss = currMiss - first.MissAPIValue
		}
		newMiss := first.Miss + deltaMiss

		deltaRequest := int64(0)
		if currRequest < first.RequestAPIValue {
			// 检测到重置（重启/内存回收/跨天）
			deltaRequest = currRequest
		} else {
			// 正常增量
			deltaRequest = currRequest - first.RequestAPIValue
		}
		newRequest := first.Request + deltaRequest

		// 更新
		if cmp.Compare(first.Hit, newHit) == 0 &&
			cmp.Compare(first.HitAPIValue, currHit) == 0 &&
			cmp.Compare(first.Miss, newMiss) == 0 &&
			cmp.Compare(first.MissAPIValue, currMiss) == 0 &&
			cmp.Compare(first.Request, newRequest) == 0 &&
			cmp.Compare(first.RequestAPIValue, currRequest) == 0 {
			return nil
		}
		err = global.GvaEntDb.DnsDnsCacheTotal.UpdateOne(first).
			SetHit(newHit).
			SetHitAPIValue(currHit).
			SetMiss(newMiss).
			SetMissAPIValue(currMiss).
			SetRequest(newRequest).
			SetRequestAPIValue(currRequest).
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
