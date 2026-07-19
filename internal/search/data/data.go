package data

import (
	"fmt"
	"log/slog"

	"github.com/google/wire"
	"github.com/olivere/elastic/v7"
	"shop/internal/search/conf"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewESClient)

// Data holds shared resources.
type Data struct {
	ES     *elastic.Client
	ESConf *conf.Data_Elasticsearch
	Logger *slog.Logger
}

// NewData initializes the data layer.
func NewData(es *elastic.Client, esConf *conf.Data_Elasticsearch, logger *slog.Logger) (*Data, func(), error) {
	d := &Data{ES: es, ESConf: esConf, Logger: logger}
	cleanup := func() {
		d.Logger.Info("closing search data resources")
		d.ES.Stop()
	}
	return d, cleanup, nil
}

// NewESClient creates an ES client and ensures the goods index exists.
func NewESClient(esConf *conf.Data_Elasticsearch, logger *slog.Logger) (*elastic.Client, error) {
	options := []elastic.ClientOptionFunc{
		elastic.SetURL(esConf.GetAddr()),
		elastic.SetSniff(esConf.GetSniff()),
		elastic.SetHealthcheck(esConf.GetHealthcheck()),
	}

	client, err := elastic.NewClient(options...)
	if err != nil {
		return nil, fmt.Errorf("create ES client: %v", err)
	}

	// Test connection
	_, _, err = client.Ping(esConf.GetAddr()).Do(nil)
	if err != nil {
		return nil, fmt.Errorf("ES ping failed: %v", err)
	}

	// Ensure index exists
	index := esConf.GetIndex()
	exists, err := client.IndexExists(index).Do(nil)
	if err != nil {
		return nil, fmt.Errorf("check index: %v", err)
	}
	if !exists {
		if err := createGoodsIndex(client, index); err != nil {
			return nil, fmt.Errorf("create index: %v", err)
		}
	}

	logger.Info("ES client initialized", "addr", esConf.GetAddr(), "index", index)
	return client, nil
}

func createGoodsIndex(client *elastic.Client, index string) error {
	mapping := `{
		"mappings": {
			"properties": {
				"id":          {"type": "long"},
				"name":        {"type": "text", "analyzer": "ik_max_word", "search_analyzer": "ik_smart"},
				"price":       {"type": "long"},
				"category_id": {"type": "long"},
				"brand":       {"type": "keyword", "fields": {"text": {"type": "text"}}},
				"stock":       {"type": "integer"},
				"sale":        {"type": "integer"},
				"tags":        {"type": "keyword"},
				"cover_image": {"type": "keyword"},
				"detail_info": {"type": "text"},
				"created_at":  {"type": "date", "format": "epoch_millis"},
				"updated_at":  {"type": "date", "format": "epoch_millis"}
			}
		}
	}`

	result, err := client.CreateIndex(index).Body(mapping).Do(nil)
	if err != nil {
		return err
	}
	if !result.Acknowledged {
		return fmt.Errorf("index creation not acknowledged")
	}
	return nil
}
