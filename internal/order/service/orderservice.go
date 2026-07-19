package service

import (
	"context"

	pb "shop/api/order/v1"
	"shop/internal/order/biz"
)

type OrderServiceService struct {
	pb.UnimplementedOrderServiceServer
	uc    *biz.OrderUsecase
	payFM *biz.PayFMConfig
}

func NewOrderServiceService(uc *biz.OrderUsecase, payFM *biz.PayFMConfig) *OrderServiceService {
	return &OrderServiceService{uc: uc, payFM: payFM}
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
	payURL, payNumber, err := s.uc.PayOrder(ctx, req.GetId(), biz.PayType(req.GetPayType()), s.payFM)
	if err != nil { return nil, err }
	return &pb.PayOrderRes{PayUrl: payURL, PayNumber: payNumber}, nil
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
