//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"shop/internal/flashsale/biz"
	"shop/internal/flashsale/data"
	"shop/internal/flashsale/server"
	"shop/internal/flashsale/service"
)

func wireApp(*etcd.Registry, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
