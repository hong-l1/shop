package biz

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// PayFMConfig holds payment FM integration settings.
type PayFMConfig struct {
	APIBaseURL  string
	MerchantNum string
	SecretKey   string
	PayType     string
	NotifyURL   string
}

// PayFMResponse is the payment FM API response.
type PayFMResponse struct {
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
	Code    int    `json:"code"`
	Data    *struct {
		ID     string `json:"id"`
		PayURL string `json:"payUrl"`
	} `json:"data"`
}

// CreatePayment signs and calls the payment FM startOrder API.
func CreatePayment(cfg *PayFMConfig, orderNo string, amount int64) (*PayFMResponse, error) {
	// Convert amount from cents to yuan string (e.g. 100 → "1.00")
	amountStr := strconv.FormatFloat(float64(amount)/100.0, 'f', 2, 64)

	// Sign: MD5(merchantNum + orderNo + amount + notifyUrl + secretKey)
	signStr := cfg.MerchantNum + orderNo + amountStr + cfg.NotifyURL + cfg.SecretKey
	sign := fmt.Sprintf("%x", md5.Sum([]byte(signStr)))

	// Build URL
	fullURL, _ := url.Parse(cfg.APIBaseURL + "/startOrder")
	q := fullURL.Query()
	q.Set("merchantNum", cfg.MerchantNum)
	q.Set("orderNo", orderNo)
	q.Set("amount", amountStr)
	q.Set("notifyUrl", cfg.NotifyURL)
	q.Set("payType", cfg.PayType)
	q.Set("sign", sign)
	fullURL.RawQuery = q.Encode()

	// POST
	resp, err := http.Post(fullURL.String(), "application/x-www-form-urlencoded", nil)
	if err != nil {
		return nil, fmt.Errorf("payment FM request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result PayFMResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("payment FM response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("payment FM: %s (code=%d)", result.Msg, result.Code)
	}
	return &result, nil
}

// PayOrder creates a payment for an order and returns the payment URL.
func (uc *OrderUsecase) PayOrder(ctx context.Context, id int64, payType PayType, cfg *PayFMConfig) (string, string, error) {
	order, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return "", "", ErrOrderNotFound
	}
	if order.Status != OrderStatusPending {
		return "", "", ErrOrderInvalidStatus
	}

	order.PayType = payType

	result, err := CreatePayment(cfg, order.Number, order.ActualPrice)
	if err != nil {
		return "", "", err
	}

	payNumber := ""
	if result.Data != nil {
		payNumber = result.Data.ID
	}

	return result.Data.PayURL, payNumber, nil
}

// HandlePayCallback processes the payment callback and updates order status.
func (uc *OrderUsecase) HandlePayCallback(ctx context.Context, orderNo, callbackStatus, payNumber string) error {
	order, err := uc.repo.FindByNumber(ctx, orderNo)
	if err != nil {
		return ErrOrderNotFound
	}
	if callbackStatus != "success" {
		return nil // ignore failed payments
	}
	if order.Status != OrderStatusPending {
		return nil // already processed
	}

	// 更新订单状态为已支付
	if err := uc.repo.UpdatePayStatus(ctx, order.ID, OrderStatusPaid, payNumber); err != nil {
		return err
	}

	// 核销优惠券 (gRPC, best effort, use coupon from order)
	_ = MarkCouponUsedGRPC(ctx, uc.clients, order.UserCouponID, order.ID)

	return nil
}
