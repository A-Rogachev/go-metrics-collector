package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"

	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/A-Rogachev/go-metrics-collector/internal/agent"
	"github.com/A-Rogachev/go-metrics-collector/internal/config"
	"github.com/A-Rogachev/go-metrics-collector/internal/logger"
	models "github.com/A-Rogachev/go-metrics-collector/internal/model"
	"github.com/A-Rogachev/go-metrics-collector/internal/signing"
)

type MetricSender interface {
	SendMetrics(models.MetricSnapshot, int) map[string]int64
	SendMetricsPeriodically(
		context.Context,
		<-chan models.MetricSnapshot,
		chan<- map[string]int64,
		int,
		logger.Logger,
	)
}

func main() {
	cfg := config.GetAgentConfig()
	appLogger := logger.ZerologAdapter{Logger: logger.GetLogger(cfg.Additional.LogLevel)}

	tempStorage := agent.NewAgentStorage()

	periodicPolling := true
	pollInterval := time.Duration(cfg.PollConfig.PollInterval) * time.Second

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	tempStorage.Collect(ctx, periodicPolling, pollInterval, appLogger)

	client := &http.Client{}
	url := "http://" + cfg.APIConfig.Address + "/updates"
	var sender MetricSender = agent.NewJSONBatchSender(
		client,
		appLogger,
		url,
		signing.NewHMACSigner(
			cfg.SecretKey,
			sha256.New,
			base64.StdEncoding,
		),
	)

	shapshotChan := make(chan models.MetricSnapshot)
	countersChan := make(chan map[string]int64)

	var wg sync.WaitGroup
	reportInterval := time.Duration(cfg.ReportConfig.ReportInterval) * time.Second

	wg.Go(func() { tempStorage.PeriodicalSnapshot(ctx, shapshotChan, reportInterval, appLogger) })
	wg.Go(func() {
		sender.SendMetricsPeriodically(
			ctx,
			shapshotChan,
			countersChan,
			cfg.RateLimit,
			appLogger,
		)
	})
	wg.Go(func() { tempStorage.SubtractCounters(ctx, countersChan, appLogger) })
	wg.Wait()
	appLogger.Info().Msg("Agent stopped gracefully")
}
