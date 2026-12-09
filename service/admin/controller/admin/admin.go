package admin

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"template-go/library/ginx"
	"template-go/library/jwt"
	"template-go/library/security"
	"template-go/logs"
	"template-go/model"
	"template-go/utils"
	"template-go/utils/constant"
	"template-go/utils/x/timex"
)

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResp struct {
	Token       string       `json:"token"`
	ExpiresAt   int64        `json:"expiresAt"`
	Permissions []string     `json:"permissions"`
	Admin       *model.Admin `json:"admin"`
}

// Login 管理员登录
func Login(c *gin.Context) {
	ctx := c.Request.Context()
	req := LoginReq{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		ginx.ResponseParamError(c)
		return
	}

	admin := &model.Admin{}
	err = admin.GetByUsername(ctx, req.Username)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	if admin.Status != 1 {
		ginx.ResponseError(c, constant.CodeUserDisabled)
		return
	}

	fingerprint := utils.MD5(req.Password + "")
	if fingerprint != admin.Password {
		ginx.ResponseError(c, constant.CodePasswordError)
		return
	}

	key, err := security.DeriveKey(security.PurposeKMSAdminLogin)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}
	jt, err := jwt.New(key, timex.Day)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	simple := constant.SimpleAdmin{
		ID:      admin.ID,
		IsSuper: admin.IsSuper == 1,
	}
	token, err := jt.GenerateToken(simple)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	admin.Password = constant.MaskedString

	loginLog := &model.AdminLoginLog{
		AdminID:   admin.ID,
		LoginIP:   c.ClientIP(),
		LoginTime: timex.GetBeijingTime(),
	}
	err = loginLog.Create(ctx)
	if err != nil {
		logs.Error(c, "更新管理员登录日志失败", zap.Error(err))
	}

	response := LoginResp{
		Token:     token,
		ExpiresAt: time.Now().Add(timex.Day).Unix(),
		Admin:     admin,
	}
	ginx.ResponseSuccess(c, response)
}
