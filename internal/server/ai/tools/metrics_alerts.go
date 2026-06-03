package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type PrometheusAlert struct {
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	State       string            `json:"state"`
	ActiveAt    string            `json:"activeAt"`
}

type PrometheusAlertsResult struct {
	Data struct {
		Alerts []PrometheusAlert `json:"alerts"`
	} `json:"data"`
}

type SimplifiedAlert struct {
	AlertName   string `json:"alert_name"`
	Description string `json:"description"`
	State       string `json:"state"`
	Duration    string `json:"duration"`
}

type PrometheusInput struct{}

func NewPrometheusAlertsTool(url string) (tool.InvokableTool, error) {
	return utils.InferTool("query_prometheus_alerts",
		"Query active alerts from Prometheus. Returns alert names, states, descriptions, and duration.",
		func(ctx context.Context, input PrometheusInput) (string, error) {
			resp, err := http.Get(url + "/api/v1/alerts")
			if err != nil {
				return "", err
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)

			var result PrometheusAlertsResult
			_ = json.Unmarshal(body, &result)

			seen := make(map[string]bool)
			simplified := make([]SimplifiedAlert, 0)
			for _, alert := range result.Data.Alerts {
				name := alert.Labels["alertname"]
				if seen[name] {
					continue
				}
				seen[name] = true

				activeTime, _ := time.Parse(time.RFC3339Nano, alert.ActiveAt)
				dur := time.Since(activeTime)

				simplified = append(simplified, SimplifiedAlert{
					AlertName:   name,
					Description: alert.Annotations["description"],
					State:       alert.State,
					Duration:    fmt.Sprintf("%dm%ds", int(dur.Minutes()), int(dur.Seconds())%60),
				})
			}
			data, _ := json.Marshal(simplified)
			return string(data), nil
		},
	)
}
