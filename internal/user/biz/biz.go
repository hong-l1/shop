package biz

import (
	"github.com/google/wire"

	"shop/internal/user/conf"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(NewUserUsecase, ProviderTopic)

// ProviderTopic extracts the Kafka topic string from config for Wire injection.
func ProviderTopic(c *conf.Kafka) string {
	return c.Topic
}
