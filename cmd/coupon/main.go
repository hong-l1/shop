package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/file"
	klog "github.com/go-kratos/kratos/v3/log"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	clientv3 "go.etcd.io/etcd/client/v3"
	_ "go.uber.org/automaxprocs"
	"shop/internal/coupon/biz"
)

var (Name = "shop.coupon"; Version = "v1.0.0"; flagconf string; id, _ = os.Hostname())

func init() { flag.StringVar(&flagconf, "conf", "../../configs/coupon.yaml", "config path") }

func newApp(logger *slog.Logger, gs *grpc.Server, hs *http.Server, reg *etcd.Registry) *kratos.App {
	return kratos.New(kratos.ID(id), kratos.Name(Name), kratos.Version(Version), kratos.Metadata(map[string]string{}), kratos.Logger(logger), kratos.Server(gs, hs), kratos.Registrar(reg))
}

func main() {
	flag.Parse()
	f, _ := os.OpenFile("log.txt", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	defer f.Close()
	logger := klog.NewLogger(slog.NewJSONHandler(f, &slog.HandlerOptions{AddSource: true, Level: slog.LevelInfo})).With(slog.String("service.id", id), slog.String("service.name", Name), slog.String("service.version", Version))

	type rawCfg struct {
		Kafka struct {
			Brokers []string `yaml:"brokers"`; Topic string `yaml:"topic"`; GroupID string `yaml:"group_id"`
		} `yaml:"kafka"`
	}
	var rc rawCfg
	c := config.New(config.WithSource(file.NewSource(flagconf)))
	defer c.Close()
	if err := c.Load(); err != nil { panic(err) }
	if err := c.Scan(&rc); err != nil { panic(err) }

	etcdClient, _ := clientv3.New(clientv3.Config{Endpoints: []string{"43.142.57.35:2379"}, DialTimeout: 5 * time.Second})
	reg := etcd.New(etcdClient)

	app, uc, cleanup, err := wireApp(reg, logger)
	if err != nil { panic(err) }
	defer cleanup()

	consumer := biz.NewConsumer(rc.Kafka.Brokers, rc.Kafka.Topic, rc.Kafka.GroupID, uc, logger)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go consumer.Start(ctx)
	logger.Info("coupon kafka consumer started", "topic", rc.Kafka.Topic, "brokers", strings.Join(rc.Kafka.Brokers, ","))
	logger.Info("coupon service starting")
	if err := app.Run(); err != nil { panic(err) }
}
