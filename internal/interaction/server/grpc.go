package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/interaction/v1"
	"shop/internal/interaction/service"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(srv *service.InteractionServiceService) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Address(":9002"),
		grpc.Middleware(
			recovery.Recovery(),
			validate.Validator(validatorFunc),
		),
	}
	s := grpc.NewServer(opts...)
	v1.RegisterInteractionServiceServer(s, srv)
	return s
}
