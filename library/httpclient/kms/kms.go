package kms

import (
	"context"
	"errors"
	"net/http"

	"template-go/library/httpclient"
	"template-go/utils/constant"
	"template-go/utils/tool/jsoniter"
)

var (
	client *Client
)

type Client struct {
	Endpoint   string
	HttpClient *httpclient.HttpClient
}

func InitClient() {
	client = &Client{
		Endpoint:   "http://127.0.0.1:12006",
		HttpClient: httpclient.CreateHttpClient(),
	}
}

func GetClient() *Client {
	return client
}

type EncryptReq struct {
	Plaintext string `json:"plaintext"`
	Purpose   string `json:"purpose"`
}

type EncryptResp struct {
	Ciphertext string `json:"ciphertext"`
}

// Encrypt 调用 kms 加密，返回 hex 密文。
// purpose 是密钥用途标签（如 security.PurposeKMSCrypt），kms 会据此派生独立的子密钥；
// 解密时必须传入相同的 purpose。
func (c *Client) Encrypt(ctx context.Context, plaintext, purpose string) (string, error) {
	var (
		resp = httpclient.CommonResp[EncryptResp]{}
		err  error
	)
	if plaintext == "" || purpose == "" {
		return "", errors.New("kms: 参数不能为空")
	}

	body, err := jsoniter.Marshal(EncryptReq{Plaintext: plaintext, Purpose: purpose})
	if err != nil {
		return "", err
	}
	fullURL := c.Endpoint + constant.BaseKMSUrlV1 + "/crypt"

	if err = c.HttpClient.Do(ctx, &resp, fullURL, http.MethodPost, nil, body); err != nil {
		return "", err
	}

	if resp.Code != constant.CodeSuccess {
		return "", errors.New("encrypt error")
	}

	return resp.Data.Ciphertext, nil
}

type DecryptReq struct {
	Ciphertext string `json:"ciphertext"`
	Purpose    string `json:"purpose"`
}

type DecryptResp struct {
	Plaintext string `json:"plaintext"`
}

// Decrypt 调用 kms 解密，传入 hex 密文和加密时使用的 purpose，返回明文
func (c *Client) Decrypt(ctx context.Context, ciphertext, purpose string) (string, error) {
	var (
		resp = httpclient.CommonResp[DecryptResp]{}
		err  error
	)
	if ciphertext == "" || purpose == "" {
		return "", errors.New("kms: 参数不能为空")
	}

	body, err := jsoniter.Marshal(DecryptReq{Ciphertext: ciphertext, Purpose: purpose})
	if err != nil {
		return "", err
	}
	fullURL := c.Endpoint + constant.BaseKMSUrlV1 + "/decrypt"

	if err = c.HttpClient.Do(ctx, &resp, fullURL, http.MethodPost, nil, body); err != nil {
		return "", err
	}

	if resp.Code != constant.CodeSuccess {
		return "", errors.New("decrypt error")
	}

	return resp.Data.Plaintext, nil
}
