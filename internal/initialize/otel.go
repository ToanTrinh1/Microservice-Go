package initialize

import (
	"context"
	"time"

	"github.com/gunk2/go-base/pkg/logger"
	"github.com/gunk2/go-base/pkg/settings"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	tracerProvider *trace.TracerProvider
	meterProvider  *metric.MeterProvider
)

func InitOTel(cfg settings.OTelSetting, log *logger.LoggerZap) func(context.Context) error {
	if !cfg.Enabled {
		log.Info("OpenTelemetry is disabled")
		return func(ctx context.Context) error { return nil }
	}

	ctx := context.Background()

	res, err := newResource(cfg)
	if err != nil {
		log.Error("Failed to create OTel resource", zap.Error(err))
		return func(ctx context.Context) error { return nil }
	}

	var shutdownFuncs []func(context.Context) error

	// Initialize tracing
	if cfg.TracingEnabled {
		tp, shutdown, err := initTracerProvider(ctx, res, cfg)
		if err != nil {
			log.Error("Failed to initialize tracer provider", zap.Error(err))
		} else {
			tracerProvider = tp
			otel.SetTracerProvider(tp)
			shutdownFuncs = append(shutdownFuncs, shutdown)
			log.Info("OpenTelemetry tracing initialized",
				zap.String("endpoint", cfg.OTLPEndpoint),
			)
		}
	}

	// Initialize metrics
	if cfg.MetricsEnabled {
		mp, shutdown, err := initMeterProvider(ctx, res, cfg)
		if err != nil {
			log.Error("Failed to initialize meter provider", zap.Error(err))
		} else {
			meterProvider = mp
			otel.SetMeterProvider(mp)
			shutdownFuncs = append(shutdownFuncs, shutdown)
			log.Info("OpenTelemetry metrics initialized")
		}
	}

	// Set global propagator
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return func(ctx context.Context) error {
		var err error
		for _, fn := range shutdownFuncs {
			if shutdownErr := fn(ctx); shutdownErr != nil {
				err = shutdownErr
			}
		}
		return err
	}
}

func newResource(cfg settings.OTelSetting) (*resource.Resource, error) {
	return resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
			attribute.String("environment", cfg.Environment),
		),
	)
}

func initTracerProvider(ctx context.Context, res *resource.Resource, cfg settings.OTelSetting) (*trace.TracerProvider, func(context.Context) error, error) {
	opts := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint(cfg.OTLPEndpoint),
	}

	if cfg.OTLPInsecure {
		opts = append(opts, otlptracegrpc.WithDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())))
		opts = append(opts, otlptracegrpc.WithInsecure())
	}

	exporter, err := otlptracegrpc.New(ctx, opts...)
	if err != nil {
		return nil, nil, err
	}

	sampler := trace.ParentBased(
		trace.TraceIDRatioBased(cfg.SamplingRate),
	)

	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter,
			trace.WithBatchTimeout(5*time.Second),
		),
		trace.WithResource(res),
		trace.WithSampler(sampler),
	)

	return tp, tp.Shutdown, nil
}

func initMeterProvider(ctx context.Context, res *resource.Resource, cfg settings.OTelSetting) (*metric.MeterProvider, func(context.Context) error, error) {
	opts := []otlpmetricgrpc.Option{
		otlpmetricgrpc.WithEndpoint(cfg.OTLPEndpoint),
	}

	if cfg.OTLPInsecure {
		opts = append(opts, otlpmetricgrpc.WithDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())))
		opts = append(opts, otlpmetricgrpc.WithInsecure())
	}

	exporter, err := otlpmetricgrpc.New(ctx, opts...)
	if err != nil {
		return nil, nil, err
	}

	mp := metric.NewMeterProvider(
		metric.WithReader(metric.NewPeriodicReader(exporter,
			metric.WithInterval(30*time.Second),
		)),
		metric.WithResource(res),
	)

	return mp, mp.Shutdown, nil
}

func GetTracerProvider() *trace.TracerProvider {
	return tracerProvider
}

func GetMeterProvider() *metric.MeterProvider {
	return meterProvider
}
