//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"shop/internal/coupon/biz"
	"shop/internal/coupon/data"
	"shop/internal/coupon/server"
	"shop/internal/coupon/service"
)

func wireApp(dsn string, reg *etcd.Registry, logger *slog.Logger) (*kratos.App, *biz.CouponUsecase, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}
