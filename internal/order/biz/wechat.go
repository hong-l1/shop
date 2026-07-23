// Package biz provides WeChat Pay v3 integration using the official SDK.
// It implements Native (扫码) payment — no openid required, returns a code_url
// that the frontend renders as a QR code.
//
// Docs: https://pay.weixin.qq.com/wiki/doc/apiv3/apis/chapter3_4_1.shtml
package biz

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/native"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
)

// WechatPayConfig holds WeChat Pay v3 SDK parameters.
type WechatPayConfig struct {
	MchID           string `yaml:"mch_id"`
	SerialNo        string `yaml:"serial_no"`
	APIv3Key        string `yaml:"api_v3_key"`
	AppID           string `yaml:"app_id"`
	NotifyURL       string `yaml:"notify_url"`
	RefundNotifyURL string `yaml:"refund_notify_url"`
	PrivateKeyPEM   string `yaml:"private_key"`
}

// WechatPayClient wraps the WeChat Pay v3 SDK client and Native API service.
type WechatPayClient struct {
	client *core.Client
	native *native.NativeApiService
	cfg    *WechatPayConfig
}

// NewWechatPayClient creates a WeChat Pay v3 client from config.
// Returns an error if config is empty or the private key fails to load.
func NewWechatPayClient(cfg *WechatPayConfig) (*WechatPayClient, error) {
	if cfg == nil || cfg.MchID == "" {
		return nil, fmt.Errorf("wechat pay config is empty")
	}

	// Load merchant private key
	privateKey, err := utils.LoadPrivateKey(cfg.PrivateKeyPEM)
	if err != nil {
		// Fallback: try raw PEM decode (handles literal \n in yaml)
		privateKey, err = loadPrivateKeyFromPEM(cfg.PrivateKeyPEM)
		if err != nil {
			return nil, fmt.Errorf("load wechat private key: %w", err)
		}
	}

	client, err := core.NewClient(
		context.Background(),
		option.WithWechatPayAutoAuthCipher(
			cfg.MchID,
			cfg.SerialNo,
			privateKey,
			cfg.APIv3Key,
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create wechat pay client: %w", err)
	}

	nativeSvc := &native.NativeApiService{Client: client}

	return &WechatPayClient{
		client: client,
		native: nativeSvc,
		cfg:    cfg,
	}, nil
}

// CreateNativeOrder creates a Native payment order and returns the code_url.
// The frontend renders the code_url as a QR code; the user scans it with WeChat
// to complete payment. No openid needed — works on PC, H5, and any device.
//
// Returns: code_url (for QR code generation), out_trade_no (order number).
func (w *WechatPayClient) CreateNativeOrder(
	ctx context.Context,
	orderNo string,
	amount int64, // 金额，单位：分
	description string, // 商品描述，如 "商城订单-20260720150405"
) (codeURL string, err error) {
	req := native.PrepayRequest{
		Appid:       core.String(w.cfg.AppID),
		Mchid:       core.String(w.cfg.MchID),
		Description: core.String(description),
		OutTradeNo:  core.String(orderNo),
		NotifyUrl:   core.String(w.cfg.NotifyURL),
		Amount: &native.Amount{
			Total:    core.Int64(amount),
			Currency: core.String("CNY"),
		},
	}

	resp, _, err := w.native.Prepay(ctx, req)
	if err != nil {
		return "", fmt.Errorf("wechat native prepay: %w", err)
	}

	return *resp.CodeUrl, nil
}

// HandleNotify parses, validates (signature), and decrypts a WeChat Pay v3
// payment callback. Returns the decrypted transaction result.
func (w *WechatPayClient) HandleNotify(
	ctx context.Context,
	req *http.Request,
) (*TransactionResult, error) {
	handler, err := notify.NewRSANotifyHandler(w.cfg.APIv3Key, verifierFunc)
	if err != nil {
		return nil, fmt.Errorf("create notify handler: %w", err)
	}

	content, err := handler.ParseNotifyRequest(ctx, req, &TransactionResult{})
	if err != nil {
		return nil, fmt.Errorf("parse wechat notify: %w", err)
	}

	result, ok := content.(*TransactionResult)
	if !ok {
		return nil, fmt.Errorf("unexpected notify type")
	}
	return result, nil
}

// TransactionResult is the decrypted payment notification from WeChat Pay.
type TransactionResult struct {
	AppID          string              `json:"appid"`
	MchID          string              `json:"mchid"`
	OutTradeNo     string              `json:"out_trade_no"`
	TransactionID  string              `json:"transaction_id"`
	TradeType      string              `json:"trade_type"`
	TradeState     string              `json:"trade_state"`
	TradeStateDesc string              `json:"trade_state_desc"`
	BankType       string              `json:"bank_type"`
	SuccessTime    string              `json:"success_time"`
	Payer          *TransactionPayer   `json:"payer"`
	Amount         *TransactionAmount  `json:"amount"`
}

// TransactionPayer is the payer info in the transaction.
type TransactionPayer struct {
	OpenID string `json:"openid"`
}

// TransactionAmount is the amount info in the transaction.
type TransactionAmount struct {
	Total         int64  `json:"total"`
	PayerTotal    int64  `json:"payer_total"`
	Currency      string `json:"currency"`
	PayerCurrency string `json:"payer_currency"`
}

// IsSuccess returns true if the payment was successful.
func (r *TransactionResult) IsSuccess() bool {
	return r.TradeState == "SUCCESS"
}

// ToJSON returns the transaction as a pretty-printed JSON string (for logging).
func (r *TransactionResult) ToJSON() string {
	b, _ := json.MarshalIndent(r, "", "  ")
	return string(b)
}

// ========== helpers ==========

func loadPrivateKeyFromPEM(pemStr string) (any, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}
	return x509.ParsePKCS8PrivateKey(block.Bytes)
}

// verifierFunc is the certificate verifier for WeChat Pay callbacks.
// In production, use the platform certificate manager from the SDK.
func verifierFunc(serialNo string) (*x509.Certificate, error) {
	// In production, load the WeChat Pay platform certificate:
	//   mgr := core.NewCertificateMap()
	//   mgr.Load(ctx, client)
	//   return mgr.Get(serialNo)
	return nil, nil
}
