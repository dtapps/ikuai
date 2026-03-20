package handlers

import (
	"ikuai/internal/global"
	"ikuai/internal/helper/gin_helper"
	"ikuai/internal/types"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/go-co-op/gocron/v2"
)

// TaskInfo 任务信息
func TaskInfo(c *gin.Context) {
	// 请求参数
	var requestParams types.TaskInfoRequest
	requestParams.Name = c.Param("name")
	if err := gin_helper.BindQueryWithDefaults(c, &requestParams); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	// 是否为HX请求
	isHXRequest := c.GetHeader("HX-Request") == "true"

	// 页面模板
	templateName := filepath.Join("fragments", "task-info.html")

	// 准备页面数据
	pageData := types.TaskInfoResponse{}

	// 检查是否为HX请求
	if !isHXRequest {

		// 填充数据
		pageData.Status = "Ok"

		c.HTML(http.StatusOK, templateName, pageData)
		return

	}

	// 获取全部任务
	jobs := global.GvaGoCron.Jobs()

	// 查找指定任务
	var targetJob gocron.Job
	for _, job := range jobs {
		if job.Name() == requestParams.Name {
			targetJob = job
			break
		}
	}

	// 检查任务是否存在
	if targetJob == nil {
		// 填充数据
		pageData.Status = "NotFound"

		c.HTML(http.StatusOK, templateName, pageData)
		return
	}

	// 提取数据
	runTime, _ := targetJob.LastRun()
	nextRunTime, _ := targetJob.NextRun()

	// 填充数据
	pageData.LastRunTime = runTime
	pageData.NextRunTime = nextRunTime
	pageData.Status = "Running"

	c.HTML(http.StatusOK, templateName, pageData)
	return
}
