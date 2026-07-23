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

func wireApp(dsn string, payFM *biz.PayFMConfig, wxPayCfg *biz.WechatPayConfig, clients *biz.GRPCClients, reg *etcd.Registry, logger *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
