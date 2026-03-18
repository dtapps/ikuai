package core

// MetricResult 返回给业务层的计算结果
type MetricResult struct {
	Delta int64 // 本次采集到的纯增量（用于写入每日表）
	Total int64 // 更新后的永久累计总数（用于写入业务总表）
}

// CalculateIncrement 通用算法：动态排行榜增量捕捉
// current: 当前接口返回的次数
// lastBase: 数据库记录的上次接口次数 (基准)
// lastTotal: 数据库记录的永久累计总数 (里程表)
func CalculateIncrement(current, lastBase, lastTotal int64) MetricResult {
	// 初始化
	if lastBase == 0 {
		return MetricResult{
			Delta: 0,
			Total: lastTotal,
		}
	}

	var delta int64

	if current >= lastBase {
		// ✅ 正常增长（完全准确）
		delta = current - lastBase
	} else {
		// ❗ 下降场景

		// 下降比例
		diff := lastBase - current

		// 👉 小幅下降：认为是滑动窗口 → 给一个“最小保守增量”
		if diff < lastBase/10 {
			// 给一点点增长（防止完全丢失）
			delta = current / 20 // ≈5% 当前值（经验值）
		} else {
			// 👉 大幅下降：认为不可判断（重置 / 大规模过期）
			delta = 0
		}
	}

	return MetricResult{
		Delta: delta,
		Total: lastTotal + delta,
	}
}
