package types

import (
	"ikuai/internal/ent"
)

// AccountPageResponse 账号管理页面数据
type AccountPageResponse struct {
	ActiveTab        string                    // 当前选中的标签: ikuai / smartdns / adguardhome
	IkuaiAccounts    []*ent.IkuaiAccount       // 爱快账号列表
	SmartDnsAccounts []*ent.SmartDnsAccount    // SmartDNS 账号列表
	AdGuardAccounts  []*ent.AdGuardHomeAccount // AdGuardHome 账号列表
}

// AccountAddRequest 添加账号请求
type AccountAddRequest struct {
	Name     string `form:"name" binding:"required"`
	BaseURL  string `form:"base_url" binding:"required"`
	Username string `form:"username"`
	Password string `form:"password"`
	Token    string `form:"token"`
	Remark   string `form:"remark"`
}

// AccountUpdateRequest 修改账号请求
type AccountUpdateRequest struct {
	ID       uint64 `form:"id" binding:"required"`
	Name     string `form:"name" binding:"required"`
	BaseURL  string `form:"base_url" binding:"required"`
	Username string `form:"username"`
	Password string `form:"password"`
	Token    string `form:"token"`
	Remark   string `form:"remark"`
}
