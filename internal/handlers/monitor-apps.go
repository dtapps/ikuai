package handlers

import (
	"ikuai/internal/ent"
	"ikuai/internal/ent/monitorappflowproto3list"
	"ikuai/internal/global"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

func MonitorApps(c *gin.Context) {
	// 准备页面数据
	pageData := types.MonitorAppsResponse{
		Now:  time.Now(),
		Apps: []*ent.MonitorAppFlowProto3List{},
	}

	var err error

	// 按下载流量倒序排
	pageData.Apps, err = global.GvaEntDb.MonitorAppFlowProto3List.Query().
		Order(ent.Desc(monitorappflowproto3list.FieldLastRawTotal)).
		All(c)

	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 渲染模板
	renderHTML(
		c,
		filepath.Join("pages", "monitor-apps.html"),
		types.BasePageData[types.MonitorAppsResponse]{
			Title: "应用流量监控",
			Data:  pageData,
		},
	)
}
