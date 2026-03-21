package core

import (
	"context"
	"fmt"
	"ikuai/internal/ent"
	"ikuai/internal/ent/ikuaimonitorappflowproto3list"
	"ikuai/internal/ent/monitormetricraw"
	"ikuai/internal/helper/ikuai"
	"time"

	"github.com/spf13/cast"
)

func CalcIkuaiMonitorAppFlowProto3ListAll(ctx context.Context) error {
	list, err := coreDb.IkuaiMonitorAppFlowProto3List.Query().
		All(ctx)
	if err != nil {
		return err
	}
	for _, item := range list {
		err = CalcIkuaiMonitorAppFlowProto3ListItem(ctx, item)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalcIkuaiMonitorAppFlowProto3ListItem(ctx context.Context, item *ent.IkuaiMonitorAppFlowProto3List) error {
	now := time.Now()

	identifier := fmt.Sprintf("%d-%s-%s", item.Appid, item.Proto1ID, item.Proto2ID)
	metricType := monitormetricraw.MetricTypeIkuaiMonitorAppFlowProto3List

	// 初始化
	if item.TotalUpLastTime.IsZero() || item.TotalDownLastTime.IsZero() || item.TotalLastTime.IsZero() {
		return coreDb.IkuaiMonitorAppFlowProto3List.UpdateOne(item).
			SetTotalUp(item.TotalUpAPIValue).
			SetTotalUpLastMax(item.TotalUpAPIValue).
			SetTotalUpLastTime(now).
			SetTotalDown(item.TotalDownAPIValue).
			SetTotalDownLastMax(item.TotalDownAPIValue).
			SetTotalDownLastTime(now).
			SetTotal(item.TotalAPIValue).
			SetTotalLastMax(item.TotalAPIValue).
			SetTotalLastTime(now).
			Exec(ctx)
	}

	// 计算新增数据
	totalUpDelta, totalUpNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTotalUp,
		item.TotalUpLastTime,
		item.TotalUpLastMax,
	)
	if err != nil {
		return err
	}
	totalDownDelta, totalDownNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTotalDown,
		item.TotalDownLastTime,
		item.TotalDownLastMax,
	)
	if err != nil {
		return err
	}
	totalDelta, totalNewMax, err := CalcDeltaFromRaw(
		ctx,
		item.AccountID,
		identifier,
		metricType,
		monitormetricraw.SubTypeTotal,
		item.TotalLastTime,
		item.TotalLastMax,
	)
	if err != nil {
		return err
	}

	// 更新
	return coreDb.IkuaiMonitorAppFlowProto3List.UpdateOne(item).
		AddTotalUp(totalUpDelta).
		SetTotalUpLastMax(totalUpNewMax).
		SetTotalUpLastTime(now).
		AddTotalDown(totalDownDelta).
		SetTotalDownLastMax(totalDownNewMax).
		SetTotalDownLastTime(now).
		AddTotal(totalDelta).
		SetTotalLastMax(totalNewMax).
		SetTotalLastTime(now).
		Exec(ctx)
}

func SyncIkuaiMonitorAppFlowProto3ListItem(ctx context.Context, account *ent.IkuaiAccount, item ikuai.ProtocolListItem, protocolMapping map[string]string) error {

	// 协议名称
	appname := protocolMapping[cast.ToString(item.AppID)]
	proto1Name := protocolMapping[item.Proto1Name]
	proto2Name := protocolMapping[item.Proto2Name]

	currTotalUp := cast.ToInt64(item.TotalUp)
	currTotalDown := cast.ToInt64(item.TotalDown)
	currTotal := currTotalUp + currTotalDown

	identifier := fmt.Sprintf("%d-%s-%s", item.AppID, item.Proto1Name, item.Proto2Name)
	metricType := monitormetricraw.MetricTypeIkuaiMonitorAppFlowProto3List

	// 写原始数据（核心）
	err := coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTotalUp).
		SetIdentifier(identifier).
		SetValue(float64(currTotalUp)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTotalDown).
		SetIdentifier(identifier).
		SetValue(float64(currTotalDown)).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = coreDb.MonitorMetricRaw.Create().
		SetAccountID(account.ID).
		SetTime(time.Now()).
		SetMetricType(metricType).
		SetSubType(monitormetricraw.SubTypeTotal).
		SetIdentifier(identifier).
		SetValue(float64(currTotal)).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 查询记录
	first, err := account.QueryMonitorAppFlowProto3Lists().
		Where(ikuaimonitorappflowproto3list.AppidEQ(item.AppID)).
		Where(ikuaimonitorappflowproto3list.Proto1IDEQ(item.Proto1Name)).
		Where(ikuaimonitorappflowproto3list.Proto2IDEQ(item.Proto2Name)).
		First(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		// 创建记录
		err = coreDb.IkuaiMonitorAppFlowProto3List.Create().
			SetAccountID(account.ID).
			SetAppid(item.AppID).
			SetAppname(appname).
			SetProto1ID(item.Proto1Name).
			SetProto1Name(proto1Name).
			SetProto2ID(item.Proto2Name).
			SetProto2Name(proto2Name).
			SetTotalUpAPIValue(currTotalUp).
			SetTotalDownAPIValue(currTotalDown).
			SetTotalAPIValue(currTotal).
			Exec(ctx)
		if err != nil {
			return err
		}
	} else {
		// 更新记录
		err = first.Update().
			SetAppname(appname).
			SetProto1Name(proto1Name).
			SetProto2Name(proto2Name).
			SetTotalUpAPIValue(currTotalUp).
			SetTotalDownAPIValue(currTotalDown).
			SetTotalAPIValue(currTotal).
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
