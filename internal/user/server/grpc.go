package server

import (
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	v1 "shop/api/user/v1"
	"shop/internal/user/conf"
	"shop/internal/user/service"

	//metrics "github.com/go-kratos/kratos/contrib/otel/v3/metrics"
	//"go.opentelemetry.io/otel"
	//otelmetric "go.opentelemetry.io/otel/metric"
)

//var (
//	_grpcMeter          = otel.Meter("shop.user.grpc")
//	_grpcMetricSeconds  otelmetric.Float64Histogram
//	_grpcMetricRequests otelmetric.Int64Counter
//)

//func init() {
//	_grpcMetricSeconds, _ = metrics.DefaultSecondsHistogram(_grpcMeter, "grpc_server_requests_seconds")
//	_grpcMetricRequests, _ = metrics.DefaultRequestsCounter(_grpcMeter, "grpc_server_requests_total")
//}

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *conf.Server, auth *conf.Auth, user *service.UserServiceService) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			//metrics.Server(
			//	metrics.WithSeconds(_grpcMetricSeconds),
			//	metrics.WithRequests(_grpcMetricRequests),
			//),
			validate.Validator(),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	v1.RegisterUserServiceServer(srv, user)
	return srv
}
