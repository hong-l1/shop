package main

import (
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/file"
	klog "github.com/go-kratos/kratos/v3/log"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	clientv3 "go.etcd.io/etcd/client/v3"
	ggrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	_ "go.uber.org/automaxprocs"
)

var (Name = "shop.flashsale"; Version = "v1.0.0"; flagconf string; id, _ = os.Hostname())
func init() { flag.StringVar(&flagconf, "conf", "../../configs/flashsale.yaml", "config path") }
func newApp(logger *slog.Logger, gs *grpc.Server, hs *http.Server, reg *etcd.Registry) *kratos.App {
	return kratos.New(kratos.ID(id), kratos.Name(Name), kratos.Version(Version), kratos.Metadata(map[string]string{}), kratos.Logger(logger), kratos.Server(gs, hs), kratos.Registrar(reg))
}

func main() {
	flag.Parse()
	f, _ := os.OpenFile("logs/shop_flashsale.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	defer f.Close()
	logger := klog.NewLogger(slog.NewJSONHandler(f, &slog.HandlerOptions{AddSource: true, Level: slog.LevelInfo})).With(slog.String("service.id", id), slog.String("service.name", Name), slog.String("service.version", Version))

	type rawCfg struct {
		Data struct {
			Redis struct {
				Addr string `yaml:"addr"`
			} `yaml:"redis"`
		} `yaml:"data"`
		Etcd struct {
			Endpoints []string `yaml:"endpoints"`
		} `yaml:"etcd"`
	}
	var rc rawCfg
	c := config.New(config.WithSource(file.NewSource(flagconf)))
	defer c.Close()
	if err := c.Load(); err != nil { panic(err) }
	if err := c.Scan(&rc); err != nil { panic(err) }

	etcdClient, err := clientv3.New(clientv3.Config{
		Endpoints: rc.Etcd.Endpoints, DialTimeout: 5 * time.Second,
	})
	if err != nil { panic(err) }
	reg := etcd.New(etcdClient)

	// gRPC client to order service for creating flash-sale orders
	dialOpts := []ggrpc.DialOption{ggrpc.WithTransportCredentials(insecure.NewCredentials())}
	orderConn, err := ggrpc.NewClient("discovery:///shop.order", dialOpts...)
	if err != nil { panic(err) }
	defer orderConn.Close()

	app, cleanup, err := wireApp(rc.Data.Redis.Addr, orderConn, reg, logger)
	if err != nil { panic(err) }
	defer cleanup()

	logger.Info("flashsale service starting")
	if err := app.Run(); err != nil { panic(err) }
}
