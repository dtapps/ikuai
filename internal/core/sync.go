package core

import (
	"context"
	"ikuai/internal/ent"
	"ikuai/internal/ent/waninterface"
	"ikuai/internal/global"
	"ikuai/internal/helper/ikuai"
	"log/slog"

	"github.com/spf13/cast"
	"golang.org/x/sync/errgroup"
)

func StartSync(ctx context.Context) (err error) {
	// 查询全部账号
	accountAll, err := global.GvaEntDb.Account.Query().
		All(ctx)
	if err != nil {
		return err
	}

	// 并发
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(10) // 最多 10 个并发

	for _, itemAccount := range accountAll {
		account := itemAccount
		eg.Go(func() error {

			// 获取爱快客户端
			ikuaiClient, err := ikuai.NewIKuaiClient(
				egCtx,
				account.BaseURL,
				account.Username,
				account.Password,
			)
			if err != nil {
				return err
			}

			// 登录
			err = ikuaiClient.Login(egCtx)
			if err != nil {
				return err
			}

			// 记录WAN接口
			err = RecordWANInterface(egCtx, account, ikuaiClient)
			if err != nil {
				return err
			}

			return nil
		})
	}

	if err = eg.Wait(); err != nil {
		return err
	}

	return nil
}

// 记录WAN接口
func RecordWANInterface(ctx context.Context, account *ent.Account, ikuaiClient *ikuai.IKuaiClient) error {

	// 获取WAN列表
	wanList, err := ikuaiClient.GetWANList(ctx)
	if err != nil {
		return err
	}
	for _, item := range wanList.Interface {
		if len(item) == 0 {
			continue
		}

		wanName := item[0]

		// 获取WAN信息
		wanInfo, err := ikuaiClient.GetWANInfo(ctx, wanName)
		if err != nil {
			return err
		}

		// 查询WAN接口
		wanInterface, err := account.QueryWanInterfaces().
			Where(waninterface.InterfaceEQ(wanInfo.WanStat.Interface)).
			First(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return err
			}
			// 创建WAN接口
			err = global.GvaEntDb.WanInterface.Create().
				SetAccountID(account.ID).
				SetInterface(wanInfo.WanStat.Interface).
				SetParentInterface(wanInfo.WanStat.ParentInterface).
				SetIPAddr(wanInfo.WanStat.IpAddr).
				SetGateway(wanInfo.WanStat.Gateway).
				SetInternet(wanInfo.WanStat.Internet).
				SetAutoSwitch(wanInfo.WanStat.AutoSwitch).
				SetResult(wanInfo.WanStat.Result).
				SetErrmsg(wanInfo.WanStat.Errmsg).
				SetComment(wanInfo.WanStat.Comment).
				SetIsp(wanInfo.WanStat.Isp).
				SetRtt(cast.ToFloat64(wanInfo.WanStat.Rtt)).
				SetTotal(wanInfo.WanStat.Total).
				Exec(ctx)
			if err != nil {
				return err
			}
		} else {

			// 处理 Total 累计值
			persistedTotal := wanInterface.Total
			currentTotal := wanInfo.WanStat.Total

			var newTotal int64

			if currentTotal < persistedTotal {
				newTotal = persistedTotal + currentTotal
				slog.DebugContext(ctx, "检测到重启，保留历史累计",
					slog.String("interface", wanInfo.WanStat.Interface),
					slog.Int64("persistedTotal", persistedTotal),
					slog.Int64("currentTotal", currentTotal),
					slog.Int64("newTotal", newTotal),
				)
			} else {
				newTotal = currentTotal
			}

			// 更新WAN接口
			err = global.GvaEntDb.WanInterface.UpdateOne(wanInterface).
				SetParentInterface(wanInfo.WanStat.ParentInterface).
				SetIPAddr(wanInfo.WanStat.IpAddr).
				SetGateway(wanInfo.WanStat.Gateway).
				SetInternet(wanInfo.WanStat.Internet).
				SetAutoSwitch(wanInfo.WanStat.AutoSwitch).
				SetResult(wanInfo.WanStat.Result).
				SetErrmsg(wanInfo.WanStat.Errmsg).
				SetComment(wanInfo.WanStat.Comment).
				SetIsp(wanInfo.WanStat.Isp).
				SetRtt(cast.ToFloat64(wanInfo.WanStat.Rtt)).
				SetTotal(newTotal).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
