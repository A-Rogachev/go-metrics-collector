package agent

import (
	"fmt"
	"io"

	"net/http"

	"github.com/A-Rogachev/go-metrics-collector/internal/logger"
	models "github.com/A-Rogachev/go-metrics-collector/internal/model"
)

type QueryParamsSender struct {
	client *http.Client
	logger logger.Logger
	URL    string
	signer Signer
}

func NewQueryParamsSender(
	client *http.Client,
	logger logger.Logger,
	baseURL string,
	signer Signer,
) *QueryParamsSender {
	return &QueryParamsSender{
		client: client,
		logger: logger,
		URL:    baseURL,
		signer: signer,
	}
}

func (s *QueryParamsSender) SendMetrics(snapshot models.MetricSnapshot, poolSize int) map[string]int64 {
	sentCounters := make(map[string]int64, 0)
	for key, value := range snapshot.Gauges {
		url := fmt.Sprintf("%s/gauge/%s/%f", s.URL, key, value)
		if err := s.SendMetric(url); err != nil {
			s.logger.Debug().Msg(err.Error())
		}
	}
	for key, value := range snapshot.Counters {
		url := fmt.Sprintf("%s/counter/%s/%d", s.URL, key, value)
		if err := s.SendMetric(url); err != nil {
			s.logger.Debug().Msg(err.Error())
			continue
		}
		sentCounters[key] = value
	}
	s.logger.Info().Msg("Metrics sent to the server via query params")
	return sentCounters
}

func (s *QueryParamsSender) SendMetric(url string) error {
	response, err := s.client.Post(url, "text/plain", nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", response.StatusCode)
	}
	_, err = io.Copy(io.Discard, response.Body)
	if err != nil {
		return err
	}
	return nil
}
