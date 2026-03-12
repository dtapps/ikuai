package handlers

import (
	"ikuai/internal/helper/sys_env"
	"ikuai/internal/types"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Captcha(c *gin.Context) {
	// 获取 ESA 注入的验证结果 Header
	verifyCode := c.GetHeader("X-Captcha-Verify-Code")

	// 获取前端传来的验签参数
	param := c.GetHeader("captcha-verify-param")

	slog.WarnContext(c, "captcha verify failed",
		slog.String("verifyCode", verifyCode),
		slog.String("param", param),
	)

	// 验证逻辑：线上看 T001，本地看 param 是否存在
	if verifyCode == "T001" || (param != "" && sys_env.GvaEnv.DEBUG == true) {
		// 下发 24 小时信任 Cookie
		c.SetCookie("site_trusted", "ok", 86400, "/", "", false, true)

		c.JSON(http.StatusOK, types.APIResponse{
			Code:    0,
			Message: "验证成功",
		})
		return
	}

	c.JSON(http.StatusUnauthorized, types.APIResponse{
		Code:    1,
		Message: "验证失败",
	})
}
