package main

import (
	"flag"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"log/slog"
	"os"

	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/file"
	klog "github.com/go-kratos/kratos/v3/log"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	clientv3 "go.etcd.io/etcd/client/v3"
	_ "go.uber.org/automaxprocs"
	"shop/internal/goods/conf"
)

var (
	Name     = "shop.goods"
	Version  = "v1.0.0"
	flagconf string
	id, _    = os.Hostname()
)

func init() { flag.StringVar(&flagconf, "conf", "../../configs/goods.yaml", "config path") }

func newApp(logger *slog.Logger, gs *grpc.Server, hs *http.Server, reg *etcd.Registry) *kratos.App {
	return kratos.New(
		kratos.ID(id), kratos.Name(Name), kratos.Version(Version),
		kratos.Metadata(map[string]string{}), kratos.Logger(logger),
		kratos.Server(gs, hs), kratos.Registrar(reg),
	)
}

func newEtcdClient(c *conf.Etcd) (*clientv3.Client, error) {
	return clientv3.New(clientv3.Config{
		Endpoints:   c.GetEndpoints(),
		DialTimeout: c.GetDialTimeout().AsDuration(),
	})
}

func main() {
	flag.Parse()
	f, _ := os.OpenFile("logs/shop_goods.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	defer f.Close()
	logger := klog.NewLogger(
		slog.NewJSONHandler(f, &slog.HandlerOptions{AddSource: true, Level: slog.LevelInfo}),
	).With(slog.String("service.id", id), slog.String("service.name", Name), slog.String("service.version", Version))

	c := config.New(config.WithSource(file.NewSource(flagconf)))
	defer c.Close()
	if err := c.Load(); err != nil {
		panic(err)
	}
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	etcdClient, err := newEtcdClient(bc.Etcd)
	if err != nil {
		panic(err)
	}
	reg := etcd.New(etcdClient)

	app, cleanup, err := wireApp(bc.Server, bc.Data, bc.Auth, reg, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	logger.Info("goods service starting")
	if err := app.Run(); err != nil {
		panic(err)
	}
}
