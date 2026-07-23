package main

import (
	"context"
	"crypto/tls"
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
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/semconv/v1.4.0"
	_ "go.uber.org/automaxprocs"
	"log/slog"
	"os"
	"shop/internal/user/conf"
)

// go build -ldflags "-X main.Version=x.y.z -X main.Name=myApp"
var (
	// Name is the name of the compiled software.
	Name = "shop.user"
	// Version is the version of the compiled software.
	Version = "v1.0.0"
	// flagconf is the config flag.
	flagconf          string
	cloudStudioDomain = "b392b3cd19f547539f4071aef5bb0cb2--16686.ap-shanghai2.cloudstudio.club"
	id, _             = os.Hostname()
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
func newetcd(conf *conf.Etcd) (*clientv3.Client, error) {
	return clientv3.New(clientv3.Config{
		Endpoints:   conf.GetEndpoints(),
		DialTimeout: conf.GetDialTimeout().AsDuration(),
	})
}

func main() {
	flag.Parse()
	f, err := os.OpenFile("logs/shop_user.log",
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
	etcdClient, err := newetcd(bc.Etcd)
	if err != nil {
		panic(err)
	}
	reg := etcd.New(etcdClient)
	telemetry, err := initTelemetry(context.TODO(), Name)
	if err != nil {
		panic(err)
	}
	app, cleanup, err := wireApp(bc.Server, bc.Data, bc.Auth, bc.Kafka, reg, logger)
	if err != nil {
		panic(err)
	}
	defer func() {
		cleanup()
		telemetry()
	}()
	// start and wait for stop signal
	if err := app.Run(); err != nil {
		panic(err)
	}
}
func initTelemetry(ctx context.Context, serviceName string) (func(), error) {
	res, _ := resource.New(ctx, resource.WithAttributes(semconv.ServiceNameKey.String(serviceName)))

	// 💡 核心改动：显式配置 TLS 客户端，跳过开发环境的证书验证风险
	traceExporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(cloudStudioDomain),
		otlptracehttp.WithURLPath("/v1/traces"),
		otlptracehttp.WithTLSClientConfig(&tls.Config{InsecureSkipVerify: true}), // 👈 强加这一行，免疫一切 TLS 握手毛病
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSyncer(traceExporter), // 保持同步实时发送
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	// Metrics 同理配置
	metricExporter, err := otlpmetrichttp.New(ctx,
		otlpmetrichttp.WithEndpoint(cloudStudioDomain),
		otlpmetrichttp.WithURLPath("/v1/metrics"),
		otlpmetrichttp.WithTLSClientConfig(&tls.Config{InsecureSkipVerify: true}), // 👈 同步免疫
	)
	if err != nil {
		return nil, err
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter)),
		sdkmetric.WithResource(res),
	)
	otel.SetMeterProvider(mp)

	return func() {
		_ = tp.Shutdown(ctx)
		_ = mp.Shutdown(ctx)
	}, nil
}
