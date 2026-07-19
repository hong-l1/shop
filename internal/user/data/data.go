package data

import (
	"context"
	"log/slog"
	"shop/internal/user/biz"
	"shop/internal/user/conf"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// txKey is the context key for storing the transaction *gorm.DB inside WithTx.
type txKey struct{}

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	wire.Bind(new(biz.TxManager), new(*Data)),
	NewUserRepo,
	NewOutboxRepo,
	NewKafkaProducer,
	NewOutboxPoller,
)

// Data is an aggregated container for data layer resources.
type Data struct {
	db            *gorm.DB
	rdb           *redis.Client
	kafkaProducer *kafka.Writer
	logger        *slog.Logger
}

// DB returns the transactional *gorm.DB if present in ctx, otherwise the plain DB.
func (d *Data) DB(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return d.db.WithContext(ctx)
}

// WithTx executes fn inside a database transaction.
func (d *Data) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// NewData initializes database and redis connections.
func NewData(c *conf.Data, logger *slog.Logger) (*Data, func(), error) {
	d := &Data{logger: logger}

	db, err := gorm.Open(mysql.Open(c.Database.Source), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}
	d.db = db

	rdb := redis.NewClient(&redis.Options{
		Network:      c.Redis.Network,
		Addr:         c.Redis.Addr,
		ReadTimeout:  c.Redis.ReadTimeout.AsDuration(),
		WriteTimeout: c.Redis.WriteTimeout.AsDuration(),
	})
	d.rdb = rdb

	cleanup := func() {
		d.logger.Info("closing the data resources")
		if d.kafkaProducer != nil {
			d.kafkaProducer.Close()
		}
		sqlDB, err := d.db.DB()
		if err == nil {
			sqlDB.Close()
		}
		d.rdb.Close()
	}
	return d, cleanup, nil
}

var _ biz.TxManager = (*Data)(nil)
