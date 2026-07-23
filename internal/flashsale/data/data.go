package data

import (
	"log/slog"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

var ProviderSet = wire.NewSet(NewData, NewRedis)

type Data struct {
	RDB    *redis.Client
	Logger *slog.Logger
}

func NewData(rdb *redis.Client, logger *slog.Logger) (*Data, func(), error) {
	d := &Data{RDB: rdb, Logger: logger}
	return d, func() { d.RDB.Close() }, nil
}

func NewRedis(redisAddr string, logger *slog.Logger) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	return rdb, nil
}
