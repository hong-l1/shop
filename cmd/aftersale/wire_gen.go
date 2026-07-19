//go:build !wireinject
// +build !wireinject
package main

import (
	"log/slog"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"; "github.com/go-kratos/kratos/v3"
	"shop/internal/aftersale/biz"; "shop/internal/aftersale/data"; "shop/internal/aftersale/server"; "shop/internal/aftersale/service"
	_ "go.uber.org/automaxprocs"
)
func wireApp(reg *etcd.Registry, logger *slog.Logger) (*kratos.App, func(), error) {
	dataData, cleanup, err := data.NewData(logger)
	if err != nil { return nil, nil, err }
	refundRepo := data.NewRefundRepo(dataData)
	aftersaleUsecase := biz.NewAftersaleUsecase(refundRepo)
	aftersaleServiceService := service.NewAftersaleServiceService(aftersaleUsecase)
	grpcServer := server.NewGRPCServer(aftersaleServiceService)
	httpServer := server.NewHTTPServer(aftersaleServiceService)
	app := newApp(logger, grpcServer, httpServer, reg)
	return app, func() { cleanup() }, nil
}
