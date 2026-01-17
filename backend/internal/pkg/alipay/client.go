package alipay

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

// Client 支付宝客户端
type Client struct {
	appID        string
	privateKey   *rsa.PrivateKey
	publicKey    *rsa.PublicKey
	notifyURL    string
	returnURL    string
	isProduction bool
}

// NewClient 创建支付宝客户端
func NewClient(cfg *config.AlipayConfig) (*Client, error) {
	// 解析私钥
	privateKey, err := parsePrivateKey(cfg.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}

	// 解析公钥
	publicKey, err := parsePublicKey(cfg.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}

	return &Client{
		appID:        cfg.AppID,
		privateKey:   privateKey,
		publicKey:    publicKey,
		notifyURL:    cfg.NotifyURL,
		returnURL:    cfg.ReturnURL,
		isProduction: cfg.IsProduction,
	}, nil
}

// CreatePagePay 创建电脑网站支付
func (c *Client) CreatePagePay(ctx context.Context, orderNo string, amount float64, subject string) (string, error) {
	// 构建业务参数
	bizContent := map[string]interface{}{
		"out_trade_no":  orderNo,
		"total_amount":  fmt.Sprintf("%.2f", amount),
		"subject":       subject,
		"product_code":  "FAST_INSTANT_TRADE_PAY",
	}
	bizContentJSON, err := json.Marshal(bizContent)
	if err != nil {
		return "", fmt.Errorf("marshal biz content: %w", err)
	}

	// 构建支付参数
	params := map[string]string{
		"app_id":      c.appID,
		"method":      "alipay.trade.page.pay",
		"charset":     "utf-8",
		"sign_type":   "RSA2",
		"timestamp":   time.Now().Format("2006-01-02 15:04:05"),
		"version":     "1.0",
		"notify_url":  c.notifyURL,
		"return_url":  c.returnURL,
		"biz_content": string(bizContentJSON),
	}

	// 签名
	sign, err := signParams(params, c.privateKey)
	if err != nil {
		return "", fmt.Errorf("sign params: %w", err)
	}
	params["sign"] = sign

	// 构建URL
	baseURL := "https://openapi.alipay.com/gateway.do"
	if !c.isProduction {
		baseURL = "https://openapi.alipaydev.com/gateway.do"
	}

	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}

	return fmt.Sprintf("%s?%s", baseURL, values.Encode()), nil
}

// VerifyCallback 验证回调签名
func (c *Client) VerifyCallback(ctx context.Context, params map[string]string) error {
	// 提取签名
	sign, ok := params["sign"]
	if !ok {
		return fmt.Errorf("sign not found in params")
	}

	// 移除sign和sign_type参数
	verifyParams := make(map[string]string)
	for k, v := range params {
		if k != "sign" && k != "sign_type" {
			verifyParams[k] = v
		}
	}

	// 验证签名
	return verifySign(verifyParams, sign, c.publicKey)
}

// signParams 签名参数
func signParams(params map[string]string, privateKey *rsa.PrivateKey) (string, error) {
	// 排序参数
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sign" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	// 构建待签名字符串
	var parts []string
	for _, k := range keys {
		v := params[k]
		if v != "" {
			parts = append(parts, fmt.Sprintf("%s=%s", k, v))
		}
	}
	signStr := strings.Join(parts, "&")

	// RSA2签名
	hash := sha256.Sum256([]byte(signStr))
	signature, err := rsa.SignPKCS1v15(nil, privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", fmt.Errorf("sign: %w", err)
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// verifySign 验证签名
func verifySign(params map[string]string, sign string, publicKey *rsa.PublicKey) error {
	// 排序参数
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 构建待签名字符串
	var parts []string
	for _, k := range keys {
		v := params[k]
		if v != "" {
			parts = append(parts, fmt.Sprintf("%s=%s", k, v))
		}
	}
	signStr := strings.Join(parts, "&")

	// 解码签名
	signature, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return fmt.Errorf("decode sign: %w", err)
	}

	// RSA2验证签名
	hash := sha256.Sum256([]byte(signStr))
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hash[:], signature)
	if err != nil {
		return fmt.Errorf("verify sign: %w", err)
	}

	return nil
}

// parsePrivateKey 解析私钥
func parsePrivateKey(keyStr string) (*rsa.PrivateKey, error) {
	// 移除PEM头尾和换行符
	keyStr = strings.ReplaceAll(keyStr, "-----BEGIN RSA PRIVATE KEY-----", "")
	keyStr = strings.ReplaceAll(keyStr, "-----END RSA PRIVATE KEY-----", "")
	keyStr = strings.ReplaceAll(keyStr, "-----BEGIN PRIVATE KEY-----", "")
	keyStr = strings.ReplaceAll(keyStr, "-----END PRIVATE KEY-----", "")
	keyStr = strings.ReplaceAll(keyStr, "\n", "")
	keyStr = strings.ReplaceAll(keyStr, "\r", "")
	keyStr = strings.TrimSpace(keyStr)

	// Base64解码
	keyBytes, err := base64.StdEncoding.DecodeString(keyStr)
	if err != nil {
		return nil, fmt.Errorf("decode base64: %w", err)
	}

	// 解析PKCS8或PKCS1格式
	key, err := x509.ParsePKCS8PrivateKey(keyBytes)
	if err != nil {
		// 尝试PKCS1格式
		key, err = x509.ParsePKCS1PrivateKey(keyBytes)
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA private key")
	}

	return rsaKey, nil
}

// parsePublicKey 解析公钥
func parsePublicKey(keyStr string) (*rsa.PublicKey, error) {
	// 移除PEM头尾和换行符
	keyStr = strings.ReplaceAll(keyStr, "-----BEGIN PUBLIC KEY-----", "")
	keyStr = strings.ReplaceAll(keyStr, "-----END PUBLIC KEY-----", "")
	keyStr = strings.ReplaceAll(keyStr, "-----BEGIN RSA PUBLIC KEY-----", "")
	keyStr = strings.ReplaceAll(keyStr, "-----END RSA PUBLIC KEY-----", "")
	keyStr = strings.ReplaceAll(keyStr, "\n", "")
	keyStr = strings.ReplaceAll(keyStr, "\r", "")
	keyStr = strings.TrimSpace(keyStr)

	// Base64解码
	keyBytes, err := base64.StdEncoding.DecodeString(keyStr)
	if err != nil {
		return nil, fmt.Errorf("decode base64: %w", err)
	}

	// 解析公钥
	pub, err := x509.ParsePKIXPublicKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}

	return rsaPub, nil
}
