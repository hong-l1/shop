package service

import (
	"context"

	pb "shop/api/cart/v1"
	"shop/internal/cart/biz"
)

type CartServiceService struct {
	pb.UnimplementedCartServiceServer
	uc *biz.CartUsecase
}

func NewCartServiceService(uc *biz.CartUsecase) *CartServiceService {
	return &CartServiceService{uc: uc}
}

func (s *CartServiceService) AddItem(ctx context.Context, req *pb.AddItemReq) (*pb.AddItemRes, error) {
	item, err := s.uc.AddItem(ctx, &biz.CartItem{
		UserID:     req.GetUserId(),
		GoodsID:    req.GetGoodsId(),
		GoodsName:  req.GetGoodsName(),
		GoodsImage: req.GetGoodsImage(),
		SkuID:      req.GetSkuId(),
		Count:      req.GetCount(),
		Price:      req.GetPrice(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.AddItemRes{Id: item.ID}, nil
}

func (s *CartServiceService) UpdateItem(ctx context.Context, req *pb.UpdateItemReq) (*pb.UpdateItemRes, error) {
	if err := s.uc.UpdateItem(ctx, req.GetId(), req.GetCount(), req.GetSelected()); err != nil {
		return nil, err
	}
	return &pb.UpdateItemRes{}, nil
}

func (s *CartServiceService) DeleteItem(ctx context.Context, req *pb.DeleteItemReq) (*pb.DeleteItemRes, error) {
	if err := s.uc.DeleteItem(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &pb.DeleteItemRes{}, nil
}

func (s *CartServiceService) GetCart(ctx context.Context, req *pb.GetCartReq) (*pb.GetCartRes, error) {
	items, totalCount, selectedCount, totalPrice, err := s.uc.GetCart(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}

	pbItems := make([]*pb.CartItem, len(items))
	for i, item := range items {
		pbItems[i] = cartItemToPB(item)
	}

	return &pb.GetCartRes{
		Items:         pbItems,
		TotalCount:    totalCount,
		SelectedCount: selectedCount,
		TotalPrice:    totalPrice,
	}, nil
}

func (s *CartServiceService) SelectAll(ctx context.Context, req *pb.SelectAllReq) (*pb.SelectAllRes, error) {
	if err := s.uc.SelectAll(ctx, req.GetUserId(), req.GetSelected()); err != nil {
		return nil, err
	}
	return &pb.SelectAllRes{}, nil
}

func (s *CartServiceService) ClearSelected(ctx context.Context, req *pb.ClearSelectedReq) (*pb.ClearSelectedRes, error) {
	count, err := s.uc.ClearSelected(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return &pb.ClearSelectedRes{DeletedCount: count}, nil
}

func cartItemToPB(item *biz.CartItem) *pb.CartItem {
	return &pb.CartItem{
		Id:         item.ID,
		UserId:     item.UserID,
		GoodsId:    item.GoodsID,
		GoodsName:  item.GoodsName,
		GoodsImage: item.GoodsImage,
		SkuId:      item.SkuID,
		Count:      item.Count,
		Price:      item.Price,
		Selected:   item.Selected,
		CreatedAt:  item.CreatedAt.UnixMilli(),
		UpdatedAt:  item.UpdatedAt.UnixMilli(),
	}
}
