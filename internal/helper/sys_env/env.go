package sys_env

import (
	"fmt"
	"os"
)

// Env 环境变量
type Env struct {
	// 是否开启调试模式
	DEBUG bool `json:"debug" env:"DEBUG"`

	// 服务地址
	SERVER_ADDR string `json:"server_addr" env:"SERVER_ADDR"`
}

// GvaEnv 全局环境变量
var GvaEnv *Env

// 初始化环境变量
func init() {
	// 内部辅助函数：查不到就返回默认值
	getVal := func(key string, defaultVal string) string {
		if val := os.Getenv(key); val != "" {
			return val
		}
		return defaultVal
	}

	// 设置变量
	GvaEnv = new(Env)
	GvaEnv.DEBUG = getVal("DEBUG", "false") == "true"
	GvaEnv.SERVER_ADDR = getVal("SERVER_ADDR", "0.0.0.0:8080")

	fmt.Println("sys_env:", GvaEnv)
}
