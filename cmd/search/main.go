package main

import (
	"context"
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
	_ "go.uber.org/automaxprocs"
	"shop/internal/search/biz"
	"shop/internal/search/conf"
)

var (Name = "shop.search"; Version = "v1.0.0"; flagconf string; id, _ = os.Hostname())

func init() { flag.StringVar(&flagconf, "conf", "../../configs/search.yaml", "config path") }

func newApp(logger *slog.Logger, gs *grpc.Server, hs *http.Server, reg *etcd.Registry) *kratos.App {
	return kratos.New(kratos.ID(id), kratos.Name(Name), kratos.Version(Version), kratos.Metadata(map[string]string{}), kratos.Logger(logger), kratos.Server(gs, hs), kratos.Registrar(reg))
}

func main() {
	flag.Parse()
	f, _ := os.OpenFile("log.txt", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	defer f.Close()
	logger := klog.NewLogger(slog.NewJSONHandler(f, &slog.HandlerOptions{AddSource: true, Level: slog.LevelInfo})).With(slog.String("service.id", id), slog.String("service.name", Name), slog.String("service.version", Version))

	c := config.New(config.WithSource(file.NewSource(flagconf)))
	defer c.Close()
	if err := c.Load(); err != nil { panic(err) }
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil { panic(err) }

	etcdClient, _ := clientv3.New(clientv3.Config{Endpoints: []string{"43.142.57.35:2379"}, DialTimeout: 5 * time.Second})
	reg := etcd.New(etcdClient)

	app, searchUC, cleanup, err := wireApp(bc.Data.Elasticsearch, reg, logger)
	if err != nil { panic(err) }
	defer cleanup()

	if bc.Binlog != nil {
		binlogSyncer := biz.NewBinlogSyncer(bc.Binlog, searchUC, logger)
		go binlogSyncer.Start(context.Background())
		logger.Info("binlog syncer started", "database", bc.Binlog.GetDatabase(), "table", bc.Binlog.GetTable())
	}

	logger.Info("search service starting")
	if err := app.Run(); err != nil { panic(err) }
}
