package biz

import (
	"github.com/google/wire"
	"shop/internal/search/conf"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(NewSearchUsecase, NewBinlogSyncer, ProviderIndex)

// ProviderIndex extracts the ES index name from config for Wire injection.
func ProviderIndex(c *conf.Data_Elasticsearch) string {
	return c.GetIndex()
}
