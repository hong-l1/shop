package service

import (
	"context"

	pb "shop/api/flashsale/v1"
	"shop/internal/flashsale/biz"
)

type FlashSaleServiceService struct {
	pb.UnimplementedFlashSaleServiceServer
	uc *biz.FlashSaleUsecase
}

func NewFlashSaleServiceService(uc *biz.FlashSaleUsecase) *FlashSaleServiceService {
	return &FlashSaleServiceService{uc: uc}
}

func (s *FlashSaleServiceService) GetList(ctx context.Context, req *pb.GetListReq) (*pb.GetListRes, error) {
	items, err := s.uc.GetList(ctx)
	if err != nil {
		return nil, err
	}
	pbItems := make([]*pb.GoodsInfo, len(items))
	for i, item := range items {
		pbItems[i] = toGoodsPB(item)
	}
	return &pb.GetListRes{Items: pbItems, Total: int32(len(pbItems))}, nil
}

func (s *FlashSaleServiceService) GetDetail(ctx context.Context, req *pb.GetDetailReq) (*pb.GetDetailRes, error) {
	items, _ := s.uc.GetList(ctx)
	for _, item := range items {
		if item.GoodsID == req.GetGoodsId() {
			return &pb.GetDetailRes{
				GoodsInfo: toGoodsPB(item),
				CanBuy:    item.AvailableStock > 0 && item.Status == 1,
			}, nil
		}
	}
	return &pb.GetDetailRes{}, nil
}

func (s *FlashSaleServiceService) CreateOrder(ctx context.Context, req *pb.CreateOrderReq) (*pb.CreateOrderRes, error) {
	r, err := s.uc.CreateOrder(ctx, req.GetUserId(), req.GetGoodsId(), req.GetCount())
	if err != nil {
		return nil, err
	}
	return &pb.CreateOrderRes{
		Success: r.Success, Message: r.Message, OrderNo: r.OrderNo,
		ResultId: r.ResultId, Status: r.Status,
	}, nil
}

func (s *FlashSaleServiceService) GetResult(ctx context.Context, req *pb.GetResultReq) (*pb.GetResultRes, error) {
	r, err := s.uc.GetResult(ctx, req.GetResultId())
	if err != nil {
		return nil, err
	}
	return &pb.GetResultRes{
		Status: r.Status, Message: r.Message, OrderNo: r.OrderNo,
		GoodsId: r.GoodsId, PayAmount: r.PayAmount,
	}, nil
}

func toGoodsPB(item *biz.GoodsItem) *pb.GoodsInfo {
	return &pb.GoodsInfo{
		GoodsId: item.GoodsID, ActivityId: item.ActivityID,
		Title: item.Title, Description: item.Description,
		OriginalPrice: item.OriginalPrice, SalePrice: item.SalePrice,
		TotalStock: item.TotalStock, AvailableStock: item.AvailableStock,
		StartTime: item.StartTime, EndTime: item.EndTime,
		Status: item.Status, ImageUrl: item.ImageURL,
	}
}
