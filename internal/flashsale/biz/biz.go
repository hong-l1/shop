package biz

import (
	"github.com/google/wire"
	"google.golang.org/grpc"

	orderV1 "shop/api/order/v1"
)

var ProviderSet = wire.NewSet(NewFlashSaleUsecase, NewOrderClient)

// NewOrderClient creates the OrderServiceClient from a gRPC connection.
func NewOrderClient(conn grpc.ClientConnInterface) orderV1.OrderServiceClient {
	return orderV1.NewOrderServiceClient(conn)
}
