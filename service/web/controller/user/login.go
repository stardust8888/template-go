package user

import (
	"time"

	"github.com/gin-gonic/gin"

	"template-go/db/redis"
	"template-go/library/ginx"
	"template-go/library/httpclient/wxapi"
	"template-go/library/security"
	"template-go/model"
	"template-go/utils"
	"template-go/utils/constant"
	"template-go/utils/tool/jsoniter"
	"template-go/utils/x/timex"
)

type GetUserPhoneReq struct {
	OpenID string `form:"openID" json:"openID" binding:"required"`
	Code   string `form:"code" json:"code" binding:"required"`
	Phone  string `form:"phone" json:"phone"`
}

type GetUserPhoneResp struct {
	OpenID string `json:"openID"`
	Phone  string `json:"phone"`
}

func GetUserPhone(c *gin.Context) {
	ctx := c.Request.Context()
	req := GetUserPhoneReq{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		ginx.ResponseParamError(c)
		return
	}

	user := &model.User{}
	exist, err := user.ExistByWxOpenID(ctx, req.OpenID)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}
	if !exist {
		ginx.ResponseNotify(c, "用户不存在，请退出重试")
		return
	}

	phone := ""
	wxResp, err := wxapi.GetClient().GetUserPhoneNumber(ctx, req.Code)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}
	phone = wxResp.PhoneInfo.PhoneNumber
	if len(phone) < 4 {
		ginx.ResponseNotify(c, "不支持的手机号")
		return
	}

	_, err = user.UpdateByID(ctx, user.ID, map[string]any{
		"phone":        "",
		"phone_suffix": phone[len(phone)-4:],
	})
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	resp := GetUserPhoneResp{
		OpenID: user.WxOpenID,
		Phone:  phone,
	}
	ginx.ResponseSuccess(c, resp)
}

type FastLoginReq struct {
	Code string `form:"code" json:"code" binding:"required"`
}

type LoginResp struct {
	Token     string      `json:"token"`
	ExpiresAt int64       `json:"expiresAt"`
	User      *model.User `json:"user"`
}

func FastLogin(c *gin.Context) {
	ctx := c.Request.Context()
	req := FastLoginReq{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		ginx.ResponseParamError(c)
		return
	}

	wxResp, err := wxapi.GetClient().GetOpenID(ctx, req.Code)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	user := &model.User{}
	exist, err := user.ExistByWxOpenID(ctx, wxResp.OpenID)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	resp := &LoginResp{}
	if !exist {
		user = &model.User{
			Username:   constant.PrefixUsername + utils.RandNumberString(6),
			Avatar:     "avatar_0" + utils.RandNumberString(1) + ".png",
			WxOpenID:   wxResp.OpenID,
			WxUnionID:  wxResp.UnionID,
			SessionKey: wxResp.SessionKey,
		}
		err = user.Create(ctx)
		if err != nil {
			ginx.ResponseServerError(c, err)
			return
		}
		resp.User = user
		ginx.ResponseData(c, constant.CodeUserNotExistGoRegister, resp)
		return
	}
	if user.Phone == "" {
		resp.User = user
		ginx.ResponseData(c, constant.CodeUserNotExistGoRegister, resp)
		return
	}

	if user.Status != 0 {
		ginx.ResponseError(c, constant.CodeUserDisabled)
		return
	}

	key, err := security.DeriveKey(security.PurposeKMSUserLogin)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	token, err := utils.AESGCMEncryptHex([]byte(req.Code), key)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	userInfo, err := jsoniter.MarshalToString(user)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}
	err = redis.Set(ctx, constant.RedisKey(constant.LoginToken, token), userInfo, timex.Month)
	if err != nil {
		ginx.ResponseServerError(c, err)
		return
	}

	resp = &LoginResp{
		Token:     token,
		ExpiresAt: time.Now().Add(timex.Month).Unix(),
		User:      user,
	}

	ginx.ResponseSuccess(c, resp)
}

func LoginOut(c *gin.Context) {
	ginx.ResponseSuccess(c, nil)
}
