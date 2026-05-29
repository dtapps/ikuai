package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitormetricraw"
	"log/slog"
	"time"
)

// CalcJob 计算所有指标
func CalcJob(ctx context.Context) {
	if err := CalcAdGuardHomeClientTopAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcAdGuardHomeClientTopAll failed", slog.Any("err", err))
	}
	if err := CalcAdGuardHomeDomainTopAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcAdGuardHomeDomainTopAll failed", slog.Any("err", err))
	}
	if err := CalcAdGuardHomeStatsTotalAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcAdGuardHomeStatsTotalAll failed", slog.Any("err", err))
	}
	if err := CalcIkuaiDnsDnsCacheTotalAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcIkuaiDnsDnsCacheTotalAll failed", slog.Any("err", err))
	}
	if err := CalcIkuaiHomepageWanStatAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcIkuaiHomepageWanStatAll failed", slog.Any("err", err))
	}
	if err := CalcIkuaiIpv6StreamAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcIkuaiIpv6StreamAll failed", slog.Any("err", err))
	}
	if err := CalcIkuaiMonitorLanipAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcIkuaiMonitorLanipAll failed", slog.Any("err", err))
	}
	if err := CalcIkuaiMonitorIfaceIfaceStreamAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcIkuaiMonitorIfaceIfaceStreamAll failed", slog.Any("err", err))
	}
	if err := CalcIkuaiMonitorAppFlowProto3ListAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcIkuaiMonitorAppFlowProto3ListAll failed", slog.Any("err", err))
	}
	if err := CalcSmartDnsClientTopAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcSmartDnsClientTopAll failed", slog.Any("err", err))
	}
	if err := CalcSmartDnsDomainTopAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcSmartDnsDomainTopAll failed", slog.Any("err", err))
	}
	if err := CalcSmartDnsStatsTotalAll(ctx); err != nil {
		coreLogger.ErrorContext(ctx, "CalcSmartDnsStatsTotalAll failed", slog.Any("err", err))
	}
}

func CalcDeltaFromRaw[IFT int64 | float64](ctx context.Context, accountID uint64, identifier string, metricType monitormetricraw.MetricType, subType monitormetricraw.SubType, lastTime time.Time, lastMax IFT) (delta IFT, newMax IFT, err error) {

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
		return IFT(0), lastMax, err
	}

	newMax = lastMax

	for _, r := range rows {
		oldValue := IFT(r.Value)
		if oldValue > newMax {
			delta += oldValue - newMax
			newMax = oldValue
		}
	}

	return
}
