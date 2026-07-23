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
	"shop/internal/order/biz"
)

var (Name = "shop.order"; Version = "v1.0.0"; flagconf string; id, _ = os.Hostname())

func init() { flag.StringVar(&flagconf, "conf", "../../configs/order.yaml", "config path") }

func newApp(logger *slog.Logger, gs *grpc.Server, hs *http.Server, reg *etcd.Registry) *kratos.App {
	return kratos.New(kratos.ID(id), kratos.Name(Name), kratos.Version(Version), kratos.Metadata(map[string]string{}), kratos.Logger(logger), kratos.Server(gs, hs), kratos.Registrar(reg))
}

func main() {
	flag.Parse()
	f, _ := os.OpenFile("logs/shop_order.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	defer f.Close()
	logger := klog.NewLogger(slog.NewJSONHandler(f, &slog.HandlerOptions{AddSource: true, Level: slog.LevelInfo})).With(slog.String("service.id", id), slog.String("service.name", Name), slog.String("service.version", Version))

	type rawCfg struct {
		Data struct {
			Database struct {
				Source string `yaml:"source"`
			} `yaml:"database"`
		} `yaml:"data"`
		PayFM struct {
			APIBaseURL  string `yaml:"api_base_url"`
			MerchantNum string `yaml:"merchant_num"`
			SecretKey   string `yaml:"secret_key"`
			PayType     string `yaml:"pay_type"`
			NotifyURL   string `yaml:"notify_url"`
		} `yaml:"payfm"`
		Wechat struct {
			MchID           string `yaml:"mch_id"`
			SerialNo        string `yaml:"serial_no"`
			APIv3Key        string `yaml:"api_v3_key"`
			AppID           string `yaml:"app_id"`
			NotifyURL       string `yaml:"notify_url"`
			RefundNotifyURL string `yaml:"refund_notify_url"`
			PrivateKeyPEM   string `yaml:"private_key"`
		} `yaml:"wechat"`
		Etcd struct {
			Endpoints []string `yaml:"endpoints"`
		} `yaml:"etcd"`
	}
	var rc rawCfg
	c := config.New(config.WithSource(file.NewSource(flagconf)))
	defer c.Close()
	if err := c.Load(); err != nil { panic(err) }
	if err := c.Scan(&rc); err != nil { panic(err) }

	payFM := &biz.PayFMConfig{
		APIBaseURL: rc.PayFM.APIBaseURL, MerchantNum: rc.PayFM.MerchantNum,
		SecretKey: rc.PayFM.SecretKey, PayType: rc.PayFM.PayType, NotifyURL: rc.PayFM.NotifyURL,
	}
	wxPayCfg := &biz.WechatPayConfig{
		MchID: rc.Wechat.MchID, SerialNo: rc.Wechat.SerialNo, APIv3Key: rc.Wechat.APIv3Key,
		AppID: rc.Wechat.AppID, NotifyURL: rc.Wechat.NotifyURL, RefundNotifyURL: rc.Wechat.RefundNotifyURL,
		PrivateKeyPEM: rc.Wechat.PrivateKeyPEM,
	}

	// etcd client for both service registry and gRPC discovery
	etcdClient, _ := clientv3.New(clientv3.Config{
		Endpoints: rc.Etcd.Endpoints, DialTimeout: 5 * time.Second,
	})
	reg := etcd.New(etcdClient)

	// gRPC client connections (etcd resolver auto-registered by contrib)
	dialOpts := []ggrpc.DialOption{ggrpc.WithTransportCredentials(insecure.NewCredentials())}
	goodsConn, _ := ggrpc.NewClient("discovery:///shop.goods", dialOpts...)
	cartConn, _ := ggrpc.NewClient("discovery:///shop.cart", dialOpts...)
	couponConn, _ := ggrpc.NewClient("discovery:///shop.coupon", dialOpts...)

	clients := &biz.GRPCClients{GoodsConn: goodsConn, CartConn: cartConn, CouponConn: couponConn}

	app, cleanup, err := wireApp(rc.Data.Database.Source, payFM, wxPayCfg, clients, reg, logger)
	if err != nil { panic(err) }
	defer cleanup()
	defer goodsConn.Close()
	defer cartConn.Close()
	defer couponConn.Close()

	logger.Info("order service starting")
	if err := app.Run(); err != nil { panic(err) }
}
