package main

import (
	"flag"
	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/file"
	klog "github.com/go-kratos/kratos/v3/log"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	clientv3 "go.etcd.io/etcd/client/v3"
	_ "go.uber.org/automaxprocs"
	"log/slog"
	"os"
	"shop/internal/user/conf"
	"time"
)

// go build -ldflags "-X main.Version=x.y.z -X main.Name=myApp"
var (
	// Name is the name of the compiled software.
	Name = "shop.user"
	// Version is the version of the compiled software.
	Version = "v1.0.0"
	// flagconf is the config flag.
	flagconf string

	id, _ = os.Hostname()
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs/user.yaml", "config path, eg: -conf user.yaml")
}

func newApp(logger *slog.Logger, gs *grpc.Server, hs *http.Server, reg *etcd.Registry) *kratos.App {
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(
			gs,
			hs,
		),
		kratos.Registrar(reg),
	)
}

func main() {
	flag.Parse()
	f, err := os.OpenFile(Name+
		"log.txt",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	defer f.Close()
	logger := klog.NewLogger(
		slog.NewJSONHandler(f, &slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelInfo,
		}),
		klog.WithExtractor(tracing.TraceAttrs),
		klog.WithFilter(
			klog.FilterKey("password"),
		),
	).With(
		slog.String("service.id", id),
		slog.String("service.name", Name),
		slog.String("service.version", Version),
	)
	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
		),
	)
	defer c.Close()
	if err := c.Load(); err != nil {
		panic(err)
	}
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}
	etcdClient, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"43.142.57.35:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		panic(err)
	}
	reg := etcd.New(etcdClient)
	app, cleanup, err := wireApp(bc.Server, bc.Data, bc.Auth, bc.Kafka, reg, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// start and wait for stop signal
	if err := app.Run(); err != nil {
		panic(err)
	}
}
