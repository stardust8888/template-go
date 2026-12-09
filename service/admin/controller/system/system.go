package system

import (
	"encoding/json"
	"strconv"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"template-go/library/ginx"
	"template-go/model"
	"template-go/repo"
	"template-go/utils/common"
)

const maxValueLen = 1024

// GetConfigListReq 系统配置列表请求
type GetConfigListReq struct {
	common.PageReq
	Name string `form:"name"` // 名称（可选）
	Desc string `form:"desc"` // 描述模糊搜索（可选）
}

// GetConfigList 获取系统配置列表（多条件筛选 + 分页）
func GetConfigList(c *gin.Context) {
	ctx := c.Request.Context()
	req := GetConfigListReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		ginx.ResponseParamError(c)
		return
	}
	req.BindDefault()

	where := map[string]any{}
	if req.Name != "" {
		where["name"] = req.Name
	}
	if req.Desc != "" {
		where["desc LIKE ?"] = "%" + req.Desc + "%"
	}

	config := &model.SystemConfig{}
	configs, total, err := config.GetByPage(ctx, where, req.Page, req.Size, "id desc")
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	ginx.ResponsePageSuccess(c, configs, req.Page, req.Size, total)
}

// GetConfigByNameReq 按名称查询配置请求
type GetConfigByNameReq struct {
	Name string `form:"name" binding:"required"`
}

// GetConfigByName 按名称查询单条系统配置
func GetConfigByName(c *gin.Context) {
	ctx := c.Request.Context()
	req := GetConfigByNameReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		ginx.ResponseParamError(c)
		return
	}

	config := &model.SystemConfig{}
	exist, err := config.ExistByName(ctx, req.Name)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}
	if !exist {
		ginx.ResponseNotify(c, "配置不存在")
		return
	}

	ginx.ResponseSuccess(c, config)
}

// UpdateConfigByNameReq 按名称更新配置请求
type UpdateConfigByNameReq struct {
	Name  string `json:"name" binding:"required"`
	Value string `json:"value"`
	Desc  string `json:"desc"` // 描述（可选，不传则不修改）
}

// UpdateConfigByName 按名称更新系统配置，值按 kind 校验格式，成功后刷新 Redis 缓存
func UpdateConfigByName(c *gin.Context) {
	ctx := c.Request.Context()
	req := UpdateConfigByNameReq{}
	if err := c.ShouldBindJSON(&req); err != nil {
		ginx.ResponseParamError(c)
		return
	}

	config := &model.SystemConfig{}
	exist, err := config.ExistByName(ctx, req.Name)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}
	if !exist {
		ginx.ResponseNotify(c, "配置不存在")
		return
	}

	if msg := validateValue(config.Kind, req.Value); msg != "" {
		ginx.ResponseNotify(c, msg)
		return
	}

	updates := map[string]any{
		"value": req.Value,
	}
	if req.Desc != "" {
		if utf8.RuneCountInString(req.Desc) > 512 {
			ginx.ResponseNotify(c, "描述过长")
			return
		}
		updates["desc"] = req.Desc
	}

	_, err = config.UpdateByID(ctx, config.ID, updates)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	config.Value = req.Value
	if req.Desc != "" {
		config.Desc = req.Desc
	}
	if err = repo.SetSystemConfigToRedis(ctx, config); err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	ginx.ResponseSuccess(c, nil)
}

// validateValue 按值类型校验配置值，返回空串表示通过，否则返回错误提示
func validateValue(kind int, value string) string {
	if utf8.RuneCountInString(value) > maxValueLen {
		return "配置值过长"
	}
	switch kind {
	case model.SystemConfigKindNumber:
		if _, err := strconv.ParseFloat(value, 64); err != nil {
			return "配置值必须为数字"
		}
	case model.SystemConfigKindJSON:
		if !json.Valid([]byte(value)) {
			return "配置值必须为合法 JSON"
		}
	}
	return ""
}
