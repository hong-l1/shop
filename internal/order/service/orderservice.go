package service

import (
	"context"
	"fmt"
	"net/http"

	pb "shop/api/order/v1"
	"shop/internal/order/biz"
)

type OrderServiceService struct {
	pb.UnimplementedOrderServiceServer
	uc       *biz.OrderUsecase
	payFM    *biz.PayFMConfig
	wxPayCfg *biz.WechatPayConfig
	wxClient *biz.WechatPayClient
}

func NewOrderServiceService(uc *biz.OrderUsecase, payFM *biz.PayFMConfig, wxPayCfg *biz.WechatPayConfig) *OrderServiceService {
	var wxClient *biz.WechatPayClient
	if wxPayCfg != nil && wxPayCfg.MchID != "" {
		c, err := biz.NewWechatPayClient(wxPayCfg)
		if err != nil {
			// Log but don't fail; wechat pay is optional
			_ = err
		} else {
			wxClient = c
		}
	}
	return &OrderServiceService{uc: uc, payFM: payFM, wxPayCfg: wxPayCfg, wxClient: wxClient}
}

func (s *OrderServiceService) CreateOrder(ctx context.Context, req *pb.CreateOrderReq) (*pb.CreateOrderRes, error) {
	items := make([]*biz.OrderGoodsItem, len(req.GetItems()))
	for i, item := range req.GetItems() {
		items[i] = &biz.OrderGoodsItem{GoodsID: item.GetGoodsId(), GoodsName: item.GetGoodsName(), GoodsImage: item.GetGoodsImage(), SkuID: item.GetSkuId(), Count: item.GetCount(), Price: item.GetPrice(), CouponPrice: item.GetCouponPrice(), ActualPrice: item.GetActualPrice(), Remark: item.GetRemark()}
	}
	order, err := s.uc.CreateOrder(ctx, &biz.Order{
		UserID: req.GetUserId(), Price: req.GetPrice(), CouponPrice: req.GetCouponPrice(), ActualPrice: req.GetActualPrice(),
		ConsigneeName: req.GetConsigneeName(), ConsigneePhone: req.GetConsigneePhone(), ConsigneeAddress: req.GetConsigneeAddress(),
		Remark: req.GetRemark(), UserCouponID: req.GetUserCouponId(),
	}, items)
	if err != nil { return nil, err }
	return &pb.CreateOrderRes{Id: order.ID, OrderNo: order.Number}, nil
}

func (s *OrderServiceService) GetOrder(ctx context.Context, req *pb.GetOrderReq) (*pb.GetOrderRes, error) {
	order, goods, err := s.uc.GetOrder(ctx, req.GetId())
	if err != nil { return nil, err }
	pbGoods := make([]*pb.OrderGoods, len(goods))
	for i, g := range goods { pbGoods[i] = &pb.OrderGoods{Id: g.ID, OrderId: g.OrderID, GoodsId: g.GoodsID, GoodsName: g.GoodsName, GoodsImage: g.GoodsImage, SkuId: g.SkuID, Count: g.Count, Price: g.Price, CouponPrice: g.CouponPrice, ActualPrice: g.ActualPrice, Remark: g.Remark} }
	return &pb.GetOrderRes{Order: orderToPB(order), Goods: pbGoods}, nil
}

func (s *OrderServiceService) ListOrders(ctx context.Context, req *pb.ListOrdersReq) (*pb.ListOrdersRes, error) {
	f := &biz.OrderListFilter{UserID: req.GetUserId(), Number: req.GetNumber(), PayType: biz.PayType(req.GetPayType()), Status: biz.OrderStatus(req.GetStatus()), ConsigneePhone: req.GetConsigneePhone(), PriceMin: req.GetPriceMin(), PriceMax: req.GetPriceMax(), Page: req.GetPage(), PageSize: req.GetPageSize()}
	if req.CreatedAtStart != nil { t := req.CreatedAtStart.AsTime(); f.CreatedAtStart = &t }
	if req.CreatedAtEnd != nil { t := req.CreatedAtEnd.AsTime(); f.CreatedAtEnd = &t }
	orders, total, err := s.uc.ListOrders(ctx, f)
	if err != nil { return nil, err }
	items := make([]*pb.OrderInfo, len(orders))
	for i, o := range orders { items[i] = orderToPB(o) }
	return &pb.ListOrdersRes{Items: items, Total: total, Page: req.GetPage(), PageSize: req.GetPageSize()}, nil
}

func (s *OrderServiceService) CancelOrder(ctx context.Context, req *pb.CancelOrderReq) (*pb.CancelOrderRes, error) {
	return &pb.CancelOrderRes{}, s.uc.CancelOrder(ctx, req.GetId(), req.GetReason())
}

func (s *OrderServiceService) PayOrder(ctx context.Context, req *pb.PayOrderReq) (*pb.PayOrderRes, error) {
	order, err := s.uc.GetOrder(ctx, req.GetId())
	if err != nil {
		return nil, biz.ErrOrderNotFound
	}
	if order.Status != biz.OrderStatusPending {
		return nil, biz.ErrOrderInvalidStatus
	}

	payType := biz.PayType(req.GetPayType())

	switch payType {
	case biz.PayTypeWechat:
		if s.wxClient == nil {
			// Fallback to PayFM if wechat is not configured
			payURL, payNumber, err := s.uc.PayOrder(ctx, req.GetId(), payType, s.payFM)
			if err != nil {
				return nil, err
			}
			return &pb.PayOrderRes{PayUrl: payURL, PayNumber: payNumber}, nil
		}
		// WeChat Pay v3 Native (扫码支付): no openid needed
		codeURL, err := s.wxClient.CreateNativeOrder(
			ctx,
			order.Number,
			order.ActualPrice,
			"商城订单-"+order.Number,
		)
		if err != nil {
			return nil, err
		}
		// Return code_url; frontend converts it to a QR code for the user to scan
		return &pb.PayOrderRes{PayUrl: codeURL, PayNumber: order.Number}, nil

	default:
		// Alipay / Unionpay → use PayFM mock
		payURL, payNumber, err := s.uc.PayOrder(ctx, req.GetId(), payType, s.payFM)
		if err != nil {
			return nil, err
		}
		return &pb.PayOrderRes{PayUrl: payURL, PayNumber: payNumber}, nil
	}
}

// HandleWechatCallback handles WeChat Pay v3 payment notification callback.
// It validates the signature, decrypts the payload, and updates the order status.
func (s *OrderServiceService) HandleWechatCallback(ctx context.Context, r *http.Request) error {
	if s.wxClient == nil {
		return fmt.Errorf("wechat pay not configured")
	}

	result, err := s.wxClient.HandleNotify(ctx, r)
	if err != nil {
		return fmt.Errorf("handle wechat notify: %w", err)
	}

	if result.IsSuccess() {
		// Update order status to PAID
		order, err := s.uc.GetOrderByNumber(ctx, result.OutTradeNo)
		if err != nil {
			return fmt.Errorf("order not found: %s", result.OutTradeNo)
		}
		return s.uc.UpdatePayStatus(ctx, order.ID, biz.OrderStatusPaid, result.TransactionID)
	}

	// Payment failed or pending — log but don't change status
	return nil
}

func (s *OrderServiceService) PayCallback(ctx context.Context, req *pb.PayCallbackReq) (*pb.PayCallbackRes, error) {
	return &pb.PayCallbackRes{}, s.uc.HandlePayCallback(ctx, req.GetOrderNo(), req.GetStatus(), req.GetPayNumber())
}

func (s *OrderServiceService) ShipOrder(ctx context.Context, req *pb.ShipOrderReq) (*pb.ShipOrderRes, error) {
	return &pb.ShipOrderRes{}, s.uc.ShipOrder(ctx, req.GetId(), req.GetTrackingNo(), req.GetCarrier())
}

func (s *OrderServiceService) ReceiveOrder(ctx context.Context, req *pb.ReceiveOrderReq) (*pb.ReceiveOrderRes, error) {
	return &pb.ReceiveOrderRes{}, s.uc.ReceiveOrder(ctx, req.GetId())
}

func orderToPB(o *biz.Order) *pb.OrderInfo {
	p := &pb.OrderInfo{Id: o.ID, Number: o.Number, UserId: o.UserID, Price: o.Price, CouponPrice: o.CouponPrice, ActualPrice: o.ActualPrice, PayType: pb.PayType(o.PayType), PayNumber: o.PayNumber, Status: pb.OrderStatus(o.Status), ConsigneeName: o.ConsigneeName, ConsigneePhone: o.ConsigneePhone, ConsigneeAddress: o.ConsigneeAddress, Remark: o.Remark, CreatedAt: o.CreatedAt.UnixMilli(), UpdatedAt: o.UpdatedAt.UnixMilli(), UserCouponId: o.UserCouponID, TrackingNo: o.TrackingNo, Carrier: o.Carrier}
	if o.PaidAt != nil { p.PaidAt = o.PaidAt.UnixMilli() }
	if o.ShippedAt != nil { p.ShippedAt = o.ShippedAt.UnixMilli() }
	if o.ReceivedAt != nil { p.ReceivedAt = o.ReceivedAt.UnixMilli() }
	return p
}
