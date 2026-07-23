//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"shop/internal/goods/biz"
	"shop/internal/goods/conf"
	"shop/internal/goods/data"
	"shop/internal/goods/server"
	"shop/internal/goods/service"
)

func wireApp(*conf.Server, *conf.Data, *conf.Auth, *etcd.Registry, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
