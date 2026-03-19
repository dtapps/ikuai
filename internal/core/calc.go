package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"time"
)

// CalcJob 计算所有指标
func CalcJob(ctx context.Context) {
	CalcAdGuardHomeClientTopAll(ctx)
	CalcAdGuardHomeDomainTopAll(ctx)
	CalcIkuaiDnsDnsCacheTotalAll(ctx)
	CalcIkuaiHomepageWanStatAll(ctx)
	CalcIkuaiIpv6StreamAll(ctx)
	CalcIkuaiMonitorLanipAll(ctx)
	CalcIkuaiMonitorIfaceIfaceStreamAll(ctx)
	CalcIkuaiMonitorAppFlowProto3ListAll(ctx)
	CalcSmartDnsClientTopAll(ctx)
	CalcSmartDnsDomainTopAll(ctx)
}

func CalcDeltaFromRaw(ctx context.Context, accountID uint64, identifier string, metricType monitormetricraw.MetricType, subType monitormetricraw.SubType, lastTime time.Time, lastMax int64) (delta int64, newMax int64, err error) {

	rows, err := coreDb.MonitorMetricRaw.Query().
		Where(
			monitormetricraw.AccountIDEQ(accountID),
			monitormetricraw.IdentifierEQ(identifier),
			monitormetricraw.MetricTypeEQ(metricType),
			monitormetricraw.SubTypeEQ(subType),
			monitormetricraw.TimeGT(lastTime),
		).
		Order(ent.Asc(monitormetricraw.FieldTime)).
		All(ctx)
	if err != nil {
		return 0, lastMax, err
	}

	newMax = lastMax

	for _, r := range rows {
		if r.Value > newMax {
			delta += r.Value - newMax
			newMax = r.Value
		}
	}

	return
}
