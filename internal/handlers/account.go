package handlers

import (
	"fmt"
	"ikuai/internal/ent"
	"ikuai/internal/ent/adguardhomeaccount"
	"ikuai/internal/ent/ikuaiaccount"
	"ikuai/internal/ent/smartdnsaccount"
	"ikuai/internal/types"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AccountPage 账号管理页面
func AccountPage(c *gin.Context) {
	// 获取当前选中的标签
	activeTab := c.DefaultQuery("tab", "ikuai")

	// 查询各服务账号列表
	ikuaiAccounts, err := handlerDb.IkuaiAccount.Query().
		Order(ent.Asc(ikuaiaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	smartDnsAccounts, err := handlerDb.SmartDnsAccount.Query().
		Order(ent.Asc(smartdnsaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	adGuardAccounts, err := handlerDb.AdGuardHomeAccount.Query().
		Order(ent.Asc(adguardhomeaccount.FieldID)).
		All(c)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	pageData := types.AccountPageResponse{
		ActiveTab:        activeTab,
		IkuaiAccounts:    ikuaiAccounts,
		SmartDnsAccounts: smartDnsAccounts,
		AdGuardAccounts:  adGuardAccounts,
	}

	renderTemplate(
		c,
		"account/index.html",
		types.BasePageData[types.AccountPageResponse]{
			Title:      "账号管理",
			Data:       pageData,
			ActiveMenu: "account",
		},
	)
}

// AccountAdd 添加账号
func AccountAdd(c *gin.Context) {
	service := c.Param("service")

	var req types.AccountAddRequest
	if err := c.ShouldBind(&req); err != nil {
		c.String(http.StatusBadRequest, "参数错误: %v", err)
		return
	}

	switch service {
	case "ikuai":
		_, err := handlerDb.IkuaiAccount.Create().
			SetName(req.Name).
			SetBaseURL(req.BaseURL).
			SetUsername(req.Username).
			SetPassword(req.Password).
			SetToken(req.Token).
			SetRemark(req.Remark).
			Save(c)
		if err != nil {
			c.String(http.StatusInternalServerError, "添加失败: %v", err)
			return
		}
	case "smartdns":
		_, err := handlerDb.SmartDnsAccount.Create().
			SetName(req.Name).
			SetBaseURL(req.BaseURL).
			SetUsername(req.Username).
			SetPassword(req.Password).
			SetRemark(req.Remark).
			Save(c)
		if err != nil {
			c.String(http.StatusInternalServerError, "添加失败: %v", err)
			return
		}
	case "adguardhome":
		_, err := handlerDb.AdGuardHomeAccount.Create().
			SetName(req.Name).
			SetBaseURL(req.BaseURL).
			SetUsername(req.Username).
			SetPassword(req.Password).
			SetRemark(req.Remark).
			Save(c)
		if err != nil {
			c.String(http.StatusInternalServerError, "添加失败: %v", err)
			return
		}
	default:
		c.String(http.StatusBadRequest, "未知服务: %s", service)
		return
	}

	c.Header("HX-Trigger", "accountChanged")
	c.String(http.StatusOK, "")
}

// AccountUpdate 修改账号
func AccountUpdate(c *gin.Context) {
	service := c.Param("service")

	var req types.AccountUpdateRequest
	if err := c.ShouldBind(&req); err != nil {
		c.String(http.StatusBadRequest, "参数错误: %v", err)
		return
	}

	switch service {
	case "ikuai":
		err := handlerDb.IkuaiAccount.UpdateOneID(req.ID).
			SetName(req.Name).
			SetBaseURL(req.BaseURL).
			SetUsername(req.Username).
			SetPassword(req.Password).
			SetToken(req.Token).
			SetRemark(req.Remark).
			Exec(c)
		if err != nil {
			c.String(http.StatusInternalServerError, "修改失败: %v", err)
			return
		}
	case "smartdns":
		err := handlerDb.SmartDnsAccount.UpdateOneID(req.ID).
			SetName(req.Name).
			SetBaseURL(req.BaseURL).
			SetUsername(req.Username).
			SetPassword(req.Password).
			SetRemark(req.Remark).
			Exec(c)
		if err != nil {
			c.String(http.StatusInternalServerError, "修改失败: %v", err)
			return
		}
	case "adguardhome":
		err := handlerDb.AdGuardHomeAccount.UpdateOneID(req.ID).
			SetName(req.Name).
			SetBaseURL(req.BaseURL).
			SetUsername(req.Username).
			SetPassword(req.Password).
			SetRemark(req.Remark).
			Exec(c)
		if err != nil {
			c.String(http.StatusInternalServerError, "修改失败: %v", err)
			return
		}
	default:
		c.String(http.StatusBadRequest, "未知服务: %s", service)
		return
	}

	c.Header("HX-Trigger", "accountChanged")
	c.String(http.StatusOK, "")
}

// AccountDelete 删除账号
func AccountDelete(c *gin.Context) {
	service := c.Param("service")
	idStr := c.Param("id")

	var id uint64
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		c.String(http.StatusBadRequest, "无效ID")
		return
	}

	switch service {
	case "ikuai":
		err := handlerDb.IkuaiAccount.DeleteOneID(id).Exec(c)
		if err != nil {
			c.String(http.StatusInternalServerError, "删除失败: %v", err)
			return
		}
	case "smartdns":
		err := handlerDb.SmartDnsAccount.DeleteOneID(id).Exec(c)
		if err != nil {
			c.String(http.StatusInternalServerError, "删除失败: %v", err)
			return
		}
	case "adguardhome":
		err := handlerDb.AdGuardHomeAccount.DeleteOneID(id).Exec(c)
		if err != nil {
			c.String(http.StatusInternalServerError, "删除失败: %v", err)
			return
		}
	default:
		c.String(http.StatusBadRequest, "未知服务: %s", service)
		return
	}

	c.Header("HX-Trigger", "accountChanged")
	c.String(http.StatusOK, "")
}
