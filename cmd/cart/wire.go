//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"shop/internal/cart/biz"
	"shop/internal/cart/data"
	"shop/internal/cart/server"
	"shop/internal/cart/service"
)

func wireApp(dsn string, reg *etcd.Registry, logger *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
