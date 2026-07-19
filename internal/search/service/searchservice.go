package service

import (
	"context"

	pb "shop/api/search/v1"
	"shop/internal/search/biz"
)

type SearchServiceService struct {
	pb.UnimplementedSearchServiceServer
	uc *biz.SearchUsecase
}

func NewSearchServiceService(uc *biz.SearchUsecase) *SearchServiceService {
	return &SearchServiceService{uc: uc}
}

// SearchGoods handles the search goods RPC.
func (s *SearchServiceService) SearchGoods(ctx context.Context, req *pb.SearchGoodsReq) (*pb.SearchGoodsRes, error) {
	result, err := s.uc.SearchGoods(ctx, &biz.SearchGoodsParams{
		Keyword:    req.GetKeyword(),
		CategoryID: req.GetCategoryId(),
		PriceMin:   req.GetPriceMin(),
		PriceMax:   req.GetPriceMax(),
		Sort:       req.GetSort(),
		Page:       req.GetPage(),
		PageSize:   req.GetPageSize(),
	})
	if err != nil {
		return nil, err
	}

	items := make([]*pb.GoodsDoc, len(result.Items))
	for i, doc := range result.Items {
		items[i] = &pb.GoodsDoc{
			Id:         doc.ID,
			Name:       doc.Name,
			Price:      doc.Price,
			CategoryId: doc.CategoryID,
			Brand:      doc.Brand,
			Stock:      doc.Stock,
			Sale:       doc.Sale,
			Tags:       doc.Tags,
			CoverImage: doc.CoverImage,
			CreatedAt:  doc.CreatedAt,
			UpdatedAt:  doc.UpdatedAt,
		}
	}

	return &pb.SearchGoodsRes{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}, nil
}
