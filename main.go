package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	expertgrpc "github.com/hivemindd/expert-service/pkg/expertgrpc"
	"github.com/hivemindd/hive-service/config"
	"github.com/hivemindd/hive-service/handlers"
	"github.com/hivemindd/hive-service/internal/hive"
	"github.com/hivemindd/hive-service/internal/store"
	"github.com/hivemindd/hive-service/pkg/hivegrpc"
	"github.com/hivemindd/kit/env"
	"github.com/hivemindd/kit/gcs"
	"github.com/hivemindd/kit/honeycomb"
	"github.com/hivemindd/kit/queue"
	"github.com/hivemindd/kit/sentry"
	"github.com/hivemindd/kit/telemetry"
	"github.com/hivemindd/kit/zaplog"

	"go.uber.org/zap"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const serviceName = "hive-service"

func main() {
	// IMPORTANT: default environment variable ENV has to be set via Makefile with values: dev, stg, prod.
	environ := os.Getenv("ENV")
	if environ == "" {
		panic("Failed to get environment variable ENV. Make sure it is set.")
	}
	//used only when local env needs to load secrets from GCP Secret Manager
	// env.SetProjectID(os.Getenv("PROJECT_ID"))
	// env.SetCredentialsFile(os.Getenv("SECRET_CREDENTIALS_PATH"))

	var conf config.Config
	if err := env.Load(&conf); err != nil {
		panic("Failed to load environment variables:" + err.Error())
	}
	conf.DatabaseURI = strings.Trim(conf.DatabaseURI, "'")

	// Setup zap logger.
	lg := zaplog.Setup(serviceName)
	logger := sentry.AttachLogger(lg, conf.SentryDSN, serviceName)
	defer logger.Sync()

	startService(&conf, logger)
}

func startService(conf *config.Config, logger *zap.Logger) {
	logger.Info("Starting", zap.String("service", serviceName), zap.String("env", string(env.Get())))

	psqlConn, err := connectPostgres(conf.DatabaseURI)
	if err != nil {
		logger.Fatal("Failed to connect to postgres", zap.String("databaseuri", conf.DatabaseURI), zap.Error(err))
	}

	// Initialize OpenTelemetry tracing with OTLP
	otlpTracerProvider, otlpShutdown := telemetry.InitTracer(serviceName, conf.OTLPEndpoint, logger)
	defer otlpShutdown()

	postgresStore := store.NewPostgresStore(psqlConn)

	gcsClient, err := gcs.NewGCSClientWithDefaultCredentials(context.Background(), conf.GCSBucketName)
	if err != nil {
		logger.Fatal("Failed to create GCS client", zap.Error(err))
	}

	expertCtx, cancelF := context.WithTimeout(context.Background(), time.Second)
	defer cancelF()
	expertConn, err := grpc.DialContext(expertCtx, conf.ExpertServiceGRPCAddr, grpc.WithBlock(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Panic("failed to dial to expert", zap.Error(err), zap.String("addr", conf.ExpertServiceGRPCAddr))
	}
	expertClient := expertgrpc.NewExpertClient(expertConn)

	q := queue.Connect(conf.Rabbit.URI)

	honeycombClient := honeycomb.Connect(conf.DatabaseURI, logger, conf.Rabbit.HONEYCOMB_EVENTS_QUEUE, q)

	hiveService := hive.NewHiveService(postgresStore, logger, gcsClient, honeycombClient, expertClient, conf, q)

	srv := &handlers.Service{
		ServiceName:    serviceName,
		Config:         conf,
		Logger:         logger,
		TracerProvider: otlpTracerProvider,
		Db:             postgresStore,
		HiveService:    hiveService,
	}

	router, err := handlers.SetupRouter(srv)
	if err != nil {
		logger.Panic("Failed to setup router", zap.Error(err))
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverPort := strings.TrimSpace(conf.GRPCServerPort)
	serverPort = strings.TrimSuffix(serverPort, ":")

	addr := conf.GRPCServerHost + ":" + serverPort

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("Error listening to grpc connections:", zap.String("addr", addr), zap.Error(err))
		panic(err)
	}
	grpcServer := grpc.NewServer()

	errCh := make(chan error, 2)

	var wg sync.WaitGroup
	wg.Add(2)

	// gRPC server goroutine
	go func() {
		defer wg.Done()
		logger.Info("Starting gRPC server", zap.String("address", addr))

		hiveGrpcServer := handlers.NewGRPCServer(srv.Logger, hiveService)
		hivegrpc.RegisterHiveServer(grpcServer, hiveGrpcServer)

		// Handle graceful shutdown
		go func() {
			<-ctx.Done()
			logger.Info("Shutting down gRPC server gracefully")
			grpcServer.GracefulStop()

		}()

		if err := grpcServer.Serve(lis); err != nil {
			logger.Error("gRPC server error", zap.Error(err))
			errCh <- err
		}
	}()

	// HTTP server goroutine
	go func() {
		defer wg.Done()
		logger.Info("Starting HTTP server", zap.String("port", conf.ServerPort))
		listenAndServe(ctx, router, conf.ServerPort, logger, errCh)
	}()

	// Error handling goroutine
	go func() {
		select {
		case err := <-errCh:
			logger.Error("Server critical error", zap.Error(err))
			stop()
		case <-ctx.Done():
			logger.Info("Shutdown signal received",
				zap.String("service", serviceName),
				zap.String("reason", "OS signal"))
			// Context was canceled, possibly due to a signal
		}
	}()

	wg.Wait()
	logger.Info("All servers have shut down")
}

func listenAndServe(ctx context.Context, router *gin.Engine, serverPort string, logger *zap.Logger, errCh chan<- error) {
	// Ensure the port has a colon prefix for HTTP server
	if !strings.HasPrefix(serverPort, ":") {
		serverPort = ":" + serverPort
	}

	srv := &http.Server{
		Addr:              serverPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Initializing the server in a goroutine so that
	// it won't block the graceful shutdown handling below
	go func() {
		logger.Info("Listening on address", zap.String("port", serverPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Error in starting hive-service", zap.Error(err), zap.String("port", serverPort))
			errCh <- err
		}
	}()

	// Listen for the interrupt signal.
	<-ctx.Done()

	logger.Info("Shutting down gracefully, press Ctrl+C again to force")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("HTTP server shutdown error",
			zap.Error(err),
			zap.String("address", serverPort))
		errCh <- err
	}

	logger.Info("Server exiting")
	os.Exit(0)
}
