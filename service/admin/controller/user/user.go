package user

import (
	"github.com/gin-gonic/gin"

	"template-go/library/ginx"
	"template-go/model"
	"template-go/utils/common"
)

// GetListReq 用户列表请求
type GetListReq struct {
	common.PageReq
	Username    string `form:"username"` // 用户名模糊搜索（可选）
	PhoneSuffix string `form:"phone_suffix"`
	Status      *int   `form:"status"` // 状态过滤 0:正常 1:禁用（可选，不传则不过滤）
}

type GetListResp struct {
	User        *model.User `json:"user"`
	Phone       string      `json:"phone"`
	PhoneSuffix string      `json:"phone_suffix"`
	Wx          string      `json:"wx"`
}

// GetList 获取用户列表（多条件筛选 + 分页）
func GetList(c *gin.Context) {
	ctx := c.Request.Context()
	req := GetListReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		ginx.ResponseParamError(c)
		return
	}
	req.BindDefault()

	where := map[string]any{}
	if req.Username != "" {
		where["username LIKE ?"] = "%" + req.Username + "%"
	}
	if req.PhoneSuffix != "" {
		where["phone_suffix"] = req.PhoneSuffix
	}
	if req.Status != nil {
		where["status"] = *req.Status
	}

	user := &model.User{}
	users, total, err := user.GetByPage(ctx, where, req.Page, req.Size, "id desc")
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	resp := make([]GetListResp, 0, len(users))
	for _, item := range users {
		resp = append(resp, GetListResp{
			User:        item,
			Phone:       item.Phone,
			PhoneSuffix: item.PhoneSuffix,
			Wx:          item.Wx,
		})
	}

	ginx.ResponsePageSuccess(c, resp, req.Page, req.Size, total)
}
