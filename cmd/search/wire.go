//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"

	"shop/internal/search/biz"
	"shop/internal/search/conf"
	"shop/internal/search/data"
	"shop/internal/search/server"
	"shop/internal/search/service"
)

func wireApp(*conf.Data_Elasticsearch, *redis.Client, *etcd.Registry, *slog.Logger) (*kratos.App, *biz.SearchUsecase, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
