package biz

import (
	"context"

	goodsV1 "shop/api/goods/v1"
	cartV1 "shop/api/cart/v1"
	couponV1 "shop/api/coupon/v1"

	"google.golang.org/grpc"
)

// GRPCClients holds gRPC client connections to dependent services
// (discovered via etcd).
type GRPCClients struct {
	GoodsConn  *grpc.ClientConn
	CartConn   *grpc.ClientConn
	CouponConn *grpc.ClientConn
}

// GoodsClient returns the goods service gRPC client.
func (c *GRPCClients) GoodsClient() goodsV1.GoodsServiceClient {
	return goodsV1.NewGoodsServiceClient(c.GoodsConn)
}

// CartClient returns the cart service gRPC client.
func (c *GRPCClients) CartClient() cartV1.CartServiceClient {
	return cartV1.NewCartServiceClient(c.CartConn)
}

// CouponClient returns the coupon (user coupon) service gRPC client.
func (c *GRPCClients) CouponClient() couponV1.UserCouponServiceClient {
	return couponV1.NewUserCouponServiceClient(c.CouponConn)
}

// ============================================================
// 跨服务调用 — 基于 gRPC + etcd 服务发现
// ============================================================

// DeductStockGRPC checks goods stock via gRPC.
func DeductStockGRPC(ctx context.Context, c *GRPCClients, goodsID int64, count int32) error {
	// 查商品详情确认库存
	resp, err := c.GoodsClient().GetGoods(ctx, &goodsV1.GetGoodsReq{Id: goodsID})
	if err != nil {
		return err
	}
	if resp.Goods.Stock < count {
		return ErrOrderInvalidArgument
	}
	// 调用 UpdateGoods 减库存 (需要 goods 服务暴露 UpdateStock 接口)
	// 暂用 UpdateGoods 代替
	_, err = c.GoodsClient().UpdateGoods(ctx, &goodsV1.UpdateGoodsReq{
		Id:    goodsID,
		Stock: resp.Goods.Stock - count,
	})
	return err
}

// ClearUserCartGRPC clears selected items via gRPC.
func ClearUserCartGRPC(ctx context.Context, c *GRPCClients, userID int64) error {
	_, err := c.CartClient().ClearSelected(ctx, &cartV1.ClearSelectedReq{UserId: userID})
	return err
}

// MarkCouponUsedGRPC marks a user coupon as used via gRPC.
func MarkCouponUsedGRPC(ctx context.Context, c *GRPCClients, userCouponID int64, orderID int64) error {
	if userCouponID <= 0 {
		return nil
	}
	_, err := c.CouponClient().Use(ctx, &couponV1.UseCouponReq{Id: userCouponID, OrderId: orderID})
	return err
}
