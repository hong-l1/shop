//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"shop/internal/interaction/biz"
	"shop/internal/interaction/data"
	"shop/internal/interaction/server"
	"shop/internal/interaction/service"
)

func wireApp(dsn string, reg *etcd.Registry, logger *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
