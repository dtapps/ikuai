package initialize

import (
	_ "time/tzdata" // 时区 https://www.itlangzi.com/s/1526209468730183680.html

	"github.com/dromara/carbon/v2"
)

// 初始化时间
func init() {
	carbon.SetTimezone(carbon.Shanghai)
	carbon.SetLocale("zh-CN")
}
