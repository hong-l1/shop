// Package metrics provides simple Counter and Gauge instrumentation
// for microservice observability. Currently uses atomic counters;
// can be swapped to Prometheus/OpenTelemetry later.
package metrics

import (
	"context"
	"sync/atomic"

	"github.com/go-kratos/kratos/v3/middleware"
)

// ============================================================
// Counter — 只增不减，统计请求数/错误数/QPS
// ============================================================
type Counter interface {
	With(lvs ...string) Counter
	Inc()
	Add(delta float64)
}

type counter struct {
	name string
	val  *atomic.Uint64
}

func NewCounter(name string) Counter {
	return &counter{name: name, val: &atomic.Uint64{}}
}

func (c *counter) With(lvs ...string) Counter { return c } // labels placeholder
func (c *counter) Inc()                        { c.val.Add(1) }
func (c *counter) Add(delta float64)           { c.val.Add(uint64(delta)) }
func (c *counter) Value() uint64               { return c.val.Load() }

// ============================================================
// Gauge — 可增可减，统计当前状态(CPU/内存/连接数等)
// ============================================================
type Gauge interface {
	With(lvs ...string) Gauge
	Set(value float64)
	Add(delta float64)
	Sub(delta float64)
}

type gauge struct {
	name string
	val  *atomic.Int64 // store as int64 millivalues for atomic ops
}

func NewGauge(name string) Gauge {
	return &gauge{name: name, val: &atomic.Int64{}}
}

func (g *gauge) With(lvs ...string) Gauge { return g }
func (g *gauge) Set(value float64)        { g.val.Store(int64(value * 1000)) }
func (g *gauge) Add(delta float64)        { g.val.Add(int64(delta * 1000)) }
func (g *gauge) Sub(delta float64)        { g.val.Add(int64(-delta * 1000)) }
func (g *gauge) Value() float64           { return float64(g.val.Load()) / 1000 }

// ============================================================
// 预定义指标
// ============================================================
var (
	RequestTotal    = NewCounter("http_request_total")
	RequestErrors   = NewCounter("http_request_errors")
	ActiveRequests  = NewGauge("http_active_requests")
	ServiceHealth   = NewGauge("service_health")
	GRPCRequestTotal  = NewCounter("grpc_request_total")
	GRPCRequestErrors = NewCounter("grpc_request_errors")
)

// ============================================================
// Kratos HTTP Middleware
// ============================================================
func HTTPMetrics() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			RequestTotal.Inc()
			ActiveRequests.Add(1)
			defer ActiveRequests.Sub(1)

			resp, err := handler(ctx, req)
			if err != nil {
				RequestErrors.Inc()
			}
			return resp, err
		}
	}
}

// GRPCMetrics is a kratos gRPC middleware that counts requests and errors.
func GRPCMetrics() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			GRPCRequestTotal.Inc()
			resp, err := handler(ctx, req)
			if err != nil {
				GRPCRequestErrors.Inc()
			}
			return resp, err
		}
	}
}

// SetHealth sets the service health gauge (1=healthy, 0=unhealthy).
func SetHealth(v float64) { ServiceHealth.Set(v) }

// Snapshot returns current values for debugging/health check.
func Snapshot() map[string]float64 {
	return map[string]float64{
		"http_request_total":    float64(RequestTotal.(*counter).Value()),
		"http_request_errors":   float64(RequestErrors.(*counter).Value()),
		"http_active_requests":  ActiveRequests.(*gauge).Value(),
		"grpc_request_total":    float64(GRPCRequestTotal.(*counter).Value()),
		"grpc_request_errors":   float64(GRPCRequestErrors.(*counter).Value()),
		"service_health":        ServiceHealth.(*gauge).Value(),
	}
}
