package biz

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/olivere/elastic/v7"
)

// SearchGoodsParams holds search parameters.
type SearchGoodsParams struct {
	Keyword    string
	CategoryID int64
	PriceMin   int64
	PriceMax   int64
	Sort       string
	Page       int32
	PageSize   int32
}

// GoodsDoc is a goods document returned from ES.
type GoodsDoc struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Price      int64  `json:"price"`
	CategoryID int64  `json:"category_id"`
	Brand      string `json:"brand"`
	Stock      int32  `json:"stock"`
	Sale       int32  `json:"sale"`
	Tags       string `json:"tags"`
	CoverImage string `json:"cover_image"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
}

// SearchResult holds the search result.
type SearchResult struct {
	Items    []*GoodsDoc
	Total    int32
	Page     int32
	PageSize int32
}

// SearchUsecase handles ES search queries.
type SearchUsecase struct {
	es    *elastic.Client
	index string
}

// NewSearchUsecase creates a SearchUsecase.
func NewSearchUsecase(es *elastic.Client, index string) *SearchUsecase {
	return &SearchUsecase{es: es, index: index}
}

// SearchGoods performs a full-text search with filters and sorting.
func (uc *SearchUsecase) SearchGoods(ctx context.Context, p *SearchGoodsParams) (*SearchResult, error) {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = 10
	}

	boolQuery := elastic.NewBoolQuery()

	if p.Keyword != "" {
		boolQuery = boolQuery.Must(
			elastic.NewMultiMatchQuery(p.Keyword, "name", "brand", "tags").
				Type("best_fields"),
		)
	}

	if p.CategoryID > 0 {
		boolQuery = boolQuery.Filter(elastic.NewTermQuery("category_id", p.CategoryID))
	}
	if p.PriceMin > 0 || p.PriceMax > 0 {
		rangeQuery := elastic.NewRangeQuery("price")
		if p.PriceMin > 0 {
			rangeQuery = rangeQuery.Gte(float64(p.PriceMin))
		}
		if p.PriceMax > 0 {
			rangeQuery = rangeQuery.Lte(float64(p.PriceMax))
		}
		boolQuery = boolQuery.Filter(rangeQuery)
	}

	from := int((p.Page - 1) * p.PageSize)
	search := uc.es.Search().
		Index(uc.index).
		Query(boolQuery).
		From(from).
		Size(int(p.PageSize))

	switch p.Sort {
	case "price_asc":
		search = search.Sort("price", true)
	case "price_desc":
		search = search.Sort("price", false)
	case "sale_desc":
		search = search.Sort("sale", false)
	case "new":
		search = search.Sort("created_at", false)
	default:
		if p.Keyword != "" {
			search = search.Sort("_score", false)
		} else {
			search = search.Sort("created_at", false)
		}
	}

	if p.Keyword != "" {
		search = search.Highlight(
			elastic.NewHighlight().
				Field("name").
				PreTags("<em>").
				PostTags("</em>"),
		)
	}

	result, err := search.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("ES search: %w", err)
	}

	items := make([]*GoodsDoc, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		var doc GoodsDoc
		if err := json.Unmarshal(hit.Source, &doc); err != nil {
			continue
		}
		items = append(items, &doc)
	}

	return &SearchResult{
		Items:    items,
		Total:    int32(result.TotalHits()),
		Page:     p.Page,
		PageSize: p.PageSize,
	}, nil
}

// IndexGoods indexes (inserts or updates) a goods document in ES.
func (uc *SearchUsecase) IndexGoods(ctx context.Context, doc *GoodsDoc) error {
	_, err := uc.es.Index().
		Index(uc.index).
		Id(fmt.Sprintf("%d", doc.ID)).
		BodyJson(doc).
		Do(ctx)
	return err
}

// DeleteGoods removes a goods document from ES.
func (uc *SearchUsecase) DeleteGoods(ctx context.Context, id int64) error {
	_, err := uc.es.Delete().
		Index(uc.index).
		Id(fmt.Sprintf("%d", id)).
		Do(ctx)
	return err
}
