package sys_env

import (
	"cmp"
	"fmt"
	"os"
)

// Env 环境变量
type Env struct {
	// 是否开启调试模式
	DEBUG bool `json:"debug" env:"DEBUG"`

	// 是否开启日志
	ENABLE_LOG bool `json:"enable_log" env:"ENABLE_LOG"`

	// 服务地址
	SERVER_ADDR string `json:"server_addr" env:"SERVER_ADDR"`

	// 任务立刻执行
	TASK_RUN_IMMEDIATELY bool `json:"task_run_immediately" env:"TASK_RUN_IMMEDIATELY"`

	// ESA 身份
	ESA_IDENTITY string `json:"esa_identity" env:"ESA_IDENTITY"`
	// ESA 场景ID
	ESA_SCENE_ID string `json:"esa_scene_id" env:"ESA_SCENE_ID"`
}

// GvaEnv 全局环境变量
var GvaEnv *Env

// 初始化环境变量
func init() {
	// 内部辅助函数：查不到就返回默认值
	getVal := func(key string, defaultVal string) string {
		return cmp.Or(os.Getenv(key), defaultVal)
	}

	// 设置变量
	GvaEnv = new(Env)
	GvaEnv.DEBUG = getVal("DEBUG", "false") == "true"

	GvaEnv.ENABLE_LOG = getVal("ENABLE_LOG", "false") == "true"

	GvaEnv.SERVER_ADDR = getVal("SERVER_ADDR", "0.0.0.0:8080")

	GvaEnv.TASK_RUN_IMMEDIATELY = getVal("TASK_RUN_IMMEDIATELY", "true") == "true"

	GvaEnv.ESA_IDENTITY = getVal("ESA_IDENTITY", "")
	GvaEnv.ESA_SCENE_ID = getVal("ESA_SCENE_ID", "")

	fmt.Printf("sys_env:%+v\n", GvaEnv)
}
