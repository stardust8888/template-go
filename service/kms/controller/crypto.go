package controller

import (
	"regexp"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"template-go/library/ginx"
	"template-go/library/security"
	"template-go/logs"
	"template-go/utils"
)

// purposePattern 限制 purpose 的字符集和长度（1~64 位小写字母、数字、-、_、.）。
// purpose 会作为 HKDF 的 info 参与子密钥派生，派生结果又按 purpose 缓存在内存里，
// 放开任意输入既能把缓存无限撑大，也容易因大小写或空格差异派生出互不相通的密钥。
var purposePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

// cryptKey 按用途取 KMS 加密子密钥。主密钥来自环境变量 KMS_MASTER_KEY 或本地密钥文件，
// 由 library/security 在启动时加载，缺失时自动生成并落盘。
// 不同 purpose 派生出的密钥互不相关：用某个 purpose 加密的密文，必须用同一个 purpose 才能解开。
func cryptKey(purpose string) ([]byte, error) {
	return security.DeriveKey(purpose)
}

type EncryptReq struct {
	Plaintext string `json:"plaintext" binding:"required"`
	Purpose   string `json:"purpose" binding:"required"` // 密钥用途，如 config-crypt
}

type EncryptResp struct {
	Ciphertext string `json:"ciphertext"`
}

func Encrypt(c *gin.Context) {
	ctx := c.Request.Context()
	req := EncryptReq{}
	if err := c.ShouldBindJSON(&req); err != nil || !purposePattern.MatchString(req.Purpose) {
		ginx.ResponseParamError(c)
		return
	}

	key, err := cryptKey(req.Purpose)
	if err != nil {
		logs.Error(ctx, "加载加密密钥失败", zap.String("purpose", req.Purpose), zap.Error(err))
		ginx.ResponseServerError(c, err)
		return
	}

	ciphertext, err := utils.AESGCMEncryptHex([]byte(req.Plaintext), key)
	if err != nil {
		logs.Error(ctx, "加密失败", zap.String("purpose", req.Purpose), zap.Error(err))
		ginx.ResponseServerError(c, err)
		return
	}

	resp := EncryptResp{
		Ciphertext: ciphertext,
	}
	ginx.ResponseSuccess(c, resp)
}

type DecryptReq struct {
	Ciphertext string `json:"ciphertext" binding:"required"`
	Purpose    string `json:"purpose" binding:"required"` // 必须与加密时的 purpose 一致
}

type DecryptResp struct {
	Plaintext string `json:"plaintext"`
}

func Decrypt(c *gin.Context) {
	ctx := c.Request.Context()
	req := DecryptReq{}
	if err := c.ShouldBindJSON(&req); err != nil || !purposePattern.MatchString(req.Purpose) {
		ginx.ResponseParamError(c)
		return
	}

	// 解密失败（hex 格式不对 / 密钥不匹配 / purpose 不对 / 密文被篡改）一律返回 CodeParamError，
	// 不区分具体原因，避免调用方利用返回码差异做 padding oracle 攻击。
	key, err := cryptKey(req.Purpose)
	if err != nil {
		logs.Error(ctx, "加载解密密钥失败", zap.String("purpose", req.Purpose), zap.Error(err))
		ginx.ResponseServerError(c, err)
		return
	}

	plaintext, err := utils.AESDecryptHex(req.Ciphertext, key)
	if err != nil {
		logs.Warn(ctx, "解密失败", zap.String("purpose", req.Purpose), zap.Error(err))
		ginx.ResponseParamError(c)
		return
	}

	resp := DecryptResp{
		Plaintext: string(plaintext),
	}
	ginx.ResponseSuccess(c, resp)
}
