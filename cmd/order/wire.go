//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"shop/internal/order/biz"
	"shop/internal/order/data"
	"shop/internal/order/server"
	"shop/internal/order/service"
)

func wireApp(*biz.PayFMConfig, *biz.GRPCClients, *etcd.Registry, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
