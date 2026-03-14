package handlers

import (
	"fmt"
	"ikuai/internal/helper/sys_env"
	"ikuai/internal/types"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Captcha(c *gin.Context) {

	// 获取 ESA 结果
	verifyCode := c.GetHeader("X-Captcha-Verify-Code")
	verifyParam := c.GetHeader("captcha-verify-param")

	handlerLogger.WarnContext(c, "verify param",
		slog.String("verifyCode", verifyCode),
		slog.String("verifyParam", verifyParam),
	)
	fmt.Println("=== Captcha 请求头列表 ===")
	for k, v := range c.Request.Header {
		fmt.Printf("%s: %v\n", k, v)
	}
	fmt.Println("================")

	if verifyParam != "" {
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

func Verify(c *gin.Context) {

	// 获取 ESA 结果
	verifyCode := c.GetHeader("captcha-verify-code")
	verifyParam := c.GetHeader("captcha-verify-param")

	handlerLogger.WarnContext(c, "verify param",
		slog.String("verifyCode", verifyCode),
		slog.String("verifyParam", verifyParam),
	)
	fmt.Println("=== Verify 请求头列表 ===")
	for k, v := range c.Request.Header {
		fmt.Printf("%s: %v\n", k, v)
	}
	fmt.Println("================")

	if !sys_env.GvaEnv.DEBUG {
		// 非调试模式，只看 T001
		if verifyCode == "T001" {
			// 下发 24 小时信任 Cookie
			c.SetCookie("site_trusted", "ok", 86400, "/", "", false, true)

			c.JSON(http.StatusOK, types.APIResponse{
				Code:    0,
				Message: "验证成功",
			})
			return
		}
	} else {
		// 调试模式，看 verifyParam 是否存在
		if verifyParam != "" {
			// 下发 24 小时信任 Cookie
			c.SetCookie("site_trusted", "ok", 86400, "/", "", false, true)

			c.JSON(http.StatusOK, types.APIResponse{
				Code:    0,
				Message: "验证成功",
			})
			return
		}
	}

	c.JSON(http.StatusUnauthorized, types.APIResponse{
		Code:    1,
		Message: "验证失败",
	})
}
