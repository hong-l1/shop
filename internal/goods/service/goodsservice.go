package service

import (
	"context"

	pb "shop/api/goods/v1"
	"shop/internal/goods/biz"
)

type GoodsServiceService struct {
	pb.UnimplementedGoodsServiceServer
	uc *biz.GoodsUsecase
}

func NewGoodsServiceService(uc *biz.GoodsUsecase) *GoodsServiceService {
	return &GoodsServiceService{uc: uc}
}

// ============ Goods ============

func (s *GoodsServiceService) CreateGoods(ctx context.Context, req *pb.CreateGoodsReq) (*pb.CreateGoodsRes, error) {
	g, err := s.uc.CreateGoods(ctx, &biz.Goods{
		Name:       req.GetName(),
		Price:      req.GetPrice(),
		CategoryID: req.GetCategoryId(),
		Brand:      req.GetBrand(),
		Stock:      req.GetStock(),
		Sale:       req.GetSale(),
		Tags:       req.GetTags(),
		DetailInfo: req.GetDetailInfo(),
		CoverImage: req.GetCoverImage(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateGoodsRes{Id: g.ID}, nil
}

func (s *GoodsServiceService) UpdateGoods(ctx context.Context, req *pb.UpdateGoodsReq) (*pb.UpdateGoodsRes, error) {
	_, err := s.uc.UpdateGoods(ctx, &biz.Goods{
		ID:         req.GetId(),
		Name:       req.GetName(),
		Price:      req.GetPrice(),
		CategoryID: req.GetCategoryId(),
		Brand:      req.GetBrand(),
		Stock:      req.GetStock(),
		Sale:       req.GetSale(),
		Tags:       req.GetTags(),
		DetailInfo: req.GetDetailInfo(),
		CoverImage: req.GetCoverImage(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.UpdateGoodsRes{}, nil
}

func (s *GoodsServiceService) DeleteGoods(ctx context.Context, req *pb.DeleteGoodsReq) (*pb.DeleteGoodsRes, error) {
	if err := s.uc.DeleteGoods(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &pb.DeleteGoodsRes{}, nil
}

func (s *GoodsServiceService) GetGoods(ctx context.Context, req *pb.GetGoodsReq) (*pb.GetGoodsRes, error) {
	g, err := s.uc.GetGoods(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &pb.GetGoodsRes{Goods: goodsInfoToPB(g)}, nil
}

func (s *GoodsServiceService) ListGoods(ctx context.Context, req *pb.ListGoodsReq) (*pb.ListGoodsRes, error) {
	items, total, err := s.uc.ListGoods(ctx, req.GetCategoryId(), req.GetKeyword(), req.GetSort(), req.GetPage(), req.GetPageSize())
	if err != nil {
		return nil, err
	}
	pbItems := make([]*pb.GoodsInfo, len(items))
	for i, g := range items {
		pbItems[i] = goodsInfoToPB(g)
	}
	return &pb.ListGoodsRes{Items: pbItems, Total: total}, nil
}

func goodsInfoToPB(g *biz.Goods) *pb.GoodsInfo {
	return &pb.GoodsInfo{
		Id:         g.ID,
		Name:       g.Name,
		Price:      g.Price,
		CategoryId: g.CategoryID,
		Brand:      g.Brand,
		Stock:      g.Stock,
		Sale:       g.Sale,
		Tags:       g.Tags,
		DetailInfo: g.DetailInfo,
		CoverImage: g.CoverImage,
		CreatedAt:  g.CreatedAt.UnixMilli(),
		UpdatedAt:  g.UpdatedAt.UnixMilli(),
	}
}

// ============ Image ============

func (s *GoodsServiceService) CreateImage(ctx context.Context, req *pb.CreateImageReq) (*pb.CreateImageRes, error) {
	img, err := s.uc.CreateImage(ctx, &biz.GoodsImage{
		GoodsID: req.GetGoodsId(),
		URL:     req.GetUrl(),
		Sort:    req.GetSort(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateImageRes{Id: img.ID}, nil
}

func (s *GoodsServiceService) DeleteImage(ctx context.Context, req *pb.DeleteImageReq) (*pb.DeleteImageRes, error) {
	if err := s.uc.DeleteImage(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &pb.DeleteImageRes{}, nil
}

func (s *GoodsServiceService) ListImages(ctx context.Context, req *pb.ListImagesReq) (*pb.ListImagesRes, error) {
	imgs, err := s.uc.ListImages(ctx, req.GetGoodsId())
	if err != nil {
		return nil, err
	}
	pbItems := make([]*pb.GoodsImage, len(imgs))
	for i, img := range imgs {
		pbItems[i] = &pb.GoodsImage{
			Id:        img.ID,
			GoodsId:   img.GoodsID,
			Url:       img.URL,
			Sort:      img.Sort,
			CreatedAt: img.CreatedAt.UnixMilli(),
		}
	}
	return &pb.ListImagesRes{Items: pbItems, Total: int32(len(pbItems))}, nil
}

// ============ Category ============

func (s *GoodsServiceService) CreateCategory(ctx context.Context, req *pb.CreateCategoryReq) (*pb.CreateCategoryRes, error) {
	c, err := s.uc.CreateCategory(ctx, &biz.Category{
		Name:     req.GetName(),
		ParentID: req.GetParentId(),
		Level:    req.GetLevel(),
		IconURL:  req.GetIconUrl(),
		Sort:     req.GetSort(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateCategoryRes{Id: c.ID}, nil
}

func (s *GoodsServiceService) UpdateCategory(ctx context.Context, req *pb.UpdateCategoryReq) (*pb.UpdateCategoryRes, error) {
	_, err := s.uc.UpdateCategory(ctx, &biz.Category{
		ID:       req.GetId(),
		Name:     req.GetName(),
		ParentID: req.GetParentId(),
		Level:    req.GetLevel(),
		IconURL:  req.GetIconUrl(),
		Sort:     req.GetSort(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.UpdateCategoryRes{}, nil
}

func (s *GoodsServiceService) DeleteCategory(ctx context.Context, req *pb.DeleteCategoryReq) (*pb.DeleteCategoryRes, error) {
	if err := s.uc.DeleteCategory(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &pb.DeleteCategoryRes{}, nil
}

func (s *GoodsServiceService) ListCategories(ctx context.Context, req *pb.ListCategoriesReq) (*pb.ListCategoriesRes, error) {
	categories, err := s.uc.ListCategories(ctx, req.GetParentId())
	if err != nil {
		return nil, err
	}
	pbItems := make([]*pb.CategoryInfo, len(categories))
	for i, c := range categories {
		pbItems[i] = categoryInfoToPB(c)
	}
	return &pb.ListCategoriesRes{Items: pbItems, Total: int32(len(pbItems))}, nil
}

func (s *GoodsServiceService) GetAllCategories(ctx context.Context, req *pb.GetAllCategoriesReq) (*pb.GetAllCategoriesRes, error) {
	categories, err := s.uc.GetAllCategories(ctx)
	if err != nil {
		return nil, err
	}
	pbItems := make([]*pb.CategoryInfo, len(categories))
	for i, c := range categories {
		pbItems[i] = categoryInfoToPB(c)
	}
	return &pb.GetAllCategoriesRes{Items: pbItems}, nil
}

func categoryInfoToPB(c *biz.Category) *pb.CategoryInfo {
	return &pb.CategoryInfo{
		Id:       c.ID,
		Name:     c.Name,
		ParentId: c.ParentID,
		Level:    c.Level,
		IconUrl:  c.IconURL,
		Sort:     c.Sort,
	}
}
