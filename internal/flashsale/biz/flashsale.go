package biz

import (
	"context"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/redis/go-redis/v9"

	orderV1 "shop/api/order/v1"
)

var (
	ErrStockInsufficient = errors.BadRequest("STOCK_INSUFFICIENT", "库存不足")
	ErrRateLimited       = errors.BadRequest("RATE_LIMITED", "请求过于频繁")
	ErrBanned            = errors.BadRequest("BANNED", "操作被限制")
)

// FlashSaleUsecase handles flash sale business logic.
type FlashSaleUsecase struct {
	rdb         *redis.Client
	orderClient orderV1.OrderServiceClient
}

func NewFlashSaleUsecase(rdb *redis.Client, orderClient orderV1.OrderServiceClient) *FlashSaleUsecase {
	return &FlashSaleUsecase{rdb: rdb, orderClient: orderClient}
}

// GetList returns flash sale goods.
func (uc *FlashSaleUsecase) GetList(ctx context.Context) ([]*GoodsItem, error) {
	// Return hardcoded demo data for MVP, can be made dynamic later
	now := time.Now().Unix()
	return []*GoodsItem{
		{GoodsID: 1001, Title: "iPhone 15 Pro Max", SalePrice: 899900, OriginalPrice: 999900,
			TotalStock: 100, AvailableStock: uc.getStock(ctx, 1001), StartTime: now - 3600, EndTime: now + 7200, Status: 1},
		{GoodsID: 1002, Title: "MacBook Pro M3", SalePrice: 1299900, OriginalPrice: 1499900,
			TotalStock: 50, AvailableStock: uc.getStock(ctx, 1002), StartTime: now - 1800, EndTime: now + 10800, Status: 1},
	}, nil
}

// CreateOrder handles the core flash-sale order flow: rate limit → anti-brush → deduct stock.
func (uc *FlashSaleUsecase) CreateOrder(ctx context.Context, userID, goodsID int64, count int32) (*OrderResult, error) {
	// 1. Rate limit
	limitKey := fmt.Sprintf("fs:rate:user:%d", userID)
	n, _ := uc.rdb.Incr(ctx, limitKey).Result()
	_ = uc.rdb.Expire(ctx, limitKey, time.Second)
	if n > 5 {
		return &OrderResult{Success: false, Message: "请求过于频繁", Status: 2}, nil
	}

	// 2. Check user purchase limit (one per user per goods)
	buyKey := fmt.Sprintf("fs:bought:%d:%d", userID, goodsID)
	if exists, _ := uc.rdb.Exists(ctx, buyKey).Result(); exists > 0 {
		return &OrderResult{Success: false, Message: "已参与过该商品秒杀", Status: 2}, nil
	}

	// 3. Atomic stock deduction via Redis DECR
	stockKey := fmt.Sprintf("fs:stock:%d", goodsID)
	stock, _ := uc.rdb.DecrBy(ctx, stockKey, int64(count)).Result()
	if stock < 0 {
		// Rollback
		uc.rdb.IncrBy(ctx, stockKey, int64(count))
		return &OrderResult{Success: false, Message: "库存不足", Status: 2}, nil
	}

	// 4. Record purchase
	uc.rdb.Set(ctx, buyKey, 1, 24*time.Hour)

	// 5. Generate order number
	orderNo := fmt.Sprintf("FS%s%04d", time.Now().Format("20060102150405"), time.Now().UnixMilli()%10000)

	// 6. Init result as "处理中" (before async order creation)
	resultKey := orderNo
	uc.rdb.HSet(ctx, resultKey, map[string]interface{}{
		"status": "0", "message": "处理中",
		"order_no": orderNo, "goods_id": goodsID, "pay_amount": uc.getPrice(goodsID),
	})
	uc.rdb.Expire(ctx, resultKey, 5*time.Minute)

	// 7. Async order processing via gRPC to order service
	go uc.processOrder(orderNo, userID, goodsID, count)

	return &OrderResult{
		Success: true, OrderNo: orderNo, ResultId: orderNo,
		Message: "秒杀成功", Status: 0,
	}, nil
}

// GetResult queries the async order result from Redis, keyed by resultID (orderNo).
func (uc *FlashSaleUsecase) GetResult(ctx context.Context, resultID string) (*OrderResult, error) {
	if resultID == "" {
		return nil, ErrRateLimited
	}
	data, err := uc.rdb.HGetAll(ctx, resultID).Result()
	if err != nil || len(data) == 0 {
		return &OrderResult{Status: 0, Message: "处理中"}, nil
	}
	return &OrderResult{
		Status:  int32(parseInt(data["status"])), Message: data["message"],
		OrderNo: data["order_no"], GoodsId: parseInt(data["goods_id"]),
		PayAmount: parseInt(data["pay_amount"]),
	}, nil
}

// InitStock sets initial stock for a goods item.
func (uc *FlashSaleUsecase) InitStock(ctx context.Context, goodsID int64, stock int32) {
	uc.rdb.Set(ctx, fmt.Sprintf("fs:stock:%d", goodsID), stock, 0)
}

// ========== private ==========

func (uc *FlashSaleUsecase) getStock(ctx context.Context, goodsID int64) int32 {
	v, _ := uc.rdb.Get(ctx, fmt.Sprintf("fs:stock:%d", goodsID)).Int()
	return int32(v)
}

func (uc *FlashSaleUsecase) getPrice(goodsID int64) int64 {
	switch goodsID {
	case 1001:
		return 899900
	case 1002:
		return 1299900
	default:
		return 0
	}
}

func (uc *FlashSaleUsecase) processOrder(orderNo string, userID, goodsID int64, count int32) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	price := uc.getPrice(goodsID)
	title := uc.getTitle(goodsID)

	_, err := uc.orderClient.CreateOrder(ctx, &orderV1.CreateOrderReq{
		UserId:           userID,
		Price:            price,
		CouponPrice:      0,
		ActualPrice:      price,
		ConsigneeName:    "秒杀用户",
		ConsigneePhone:   "00000000000",
		ConsigneeAddress: "秒杀订单（待完善地址）",
		Remark:           fmt.Sprintf("秒杀订单 goods=%d count=%d", goodsID, count),
		Items: []*orderV1.OrderGoodsItem{
			{
				GoodsId:    goodsID,
				GoodsName:  title,
				GoodsImage: "",
				SkuId:      0,
				Count:      count,
				Price:      price,
				ActualPrice: price,
			},
		},
	})

	// Update result in Redis keyed by orderNo (matches GetResult query key)
	if err != nil {
		uc.rdb.HSet(ctx, orderNo, map[string]interface{}{
			"status": "3", "message": fmt.Sprintf("订单创建失败: %v", err),
			"order_no": orderNo, "goods_id": goodsID, "pay_amount": price,
		})
		return
	}

	uc.rdb.HSet(ctx, orderNo, map[string]interface{}{
		"status": "1", "message": "秒杀成功",
		"order_no": orderNo, "goods_id": goodsID, "pay_amount": price,
	})
	uc.rdb.Expire(ctx, orderNo, 5*time.Minute)
}

func (uc *FlashSaleUsecase) getTitle(goodsID int64) string {
	switch goodsID {
	case 1001:
		return "iPhone 15 Pro Max"
	case 1002:
		return "MacBook Pro M3"
	default:
		return fmt.Sprintf("秒杀商品#%d", goodsID)
	}
}

// ========== types ==========

type GoodsItem struct {
	GoodsID        int64
	ActivityID     int64
	Title          string
	Description    string
	OriginalPrice  int64
	SalePrice      int64
	TotalStock     int32
	AvailableStock int32
	StartTime      int64
	EndTime        int64
	Status         int32
	ImageURL       string
}

type OrderResult struct {
	Success   bool
	Message   string
	OrderNo   string
	ResultId  string
	Status    int32
	GoodsId   int64
	PayAmount int64
}

func parseInt(s string) int64 {
	var n int64
	fmt.Sscanf(s, "%d", &n)
	return n
}
