package embeder

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"

	"github.com/cloudwego/eino/components/embedding"
	"OnCallAgent/pkg/config"
)

type EmbeddingServer interface {
	Embedding(ctx context.Context, text []string) ([][]float64, error)
	Average(embeddings [][]float64) ([]float64, error)
	Normalize(embeddings []float64) []float64
}

type embeddingServer struct {
	embedder embedding.Embedder
}

type visionEmbedder struct {
	apiKey string
	model  string
}

type arkEmbeddingInputItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type arkEmbeddingRequest struct {
	Model string                  `json:"model"`
	Input []arkEmbeddingInputItem `json:"input"`
}

type arkEmbeddingItem struct {
	Index     int       `json:"index"`
	Embedding []float64 `json:"embedding"`
}

type arkEmbeddingResponse struct {
	Data   json.RawMessage `json:"data"`
	Result *struct {
		Data json.RawMessage `json:"Data"`
	} `json:"Result"`
}

func parseEmbeddingData(raw json.RawMessage) ([]float64, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, nil
	}
	if trimmed[0] == '[' {
		var items []arkEmbeddingItem
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, err
		}
		if len(items) > 0 {
			return items[0].Embedding, nil
		}
	} else if trimmed[0] == '{' {
		var item arkEmbeddingItem
		if err := json.Unmarshal(trimmed, &item); err != nil {
			return nil, err
		}
		return item.Embedding, nil
	}
	return nil, fmt.Errorf("unexpected json format for embedding data")
}

func (v *visionEmbedder) EmbedStrings(ctx context.Context, texts []string, opts ...embedding.Option) ([][]float64, error) {
	results := make([][]float64, len(texts))
	for idx, text := range texts {
		reqBody := arkEmbeddingRequest{
			Model: v.model,
			Input: []arkEmbeddingInputItem{
				{
					Type: "text",
					Text: text,
				},
			},
		}

		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, "POST", "https://ark.cn-beijing.volces.com/api/v3/embeddings/multimodal", bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, err
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+v.apiKey)
		req.Header.Set("Connection", "close")

		tr := &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
				MinVersion:         tls.VersionTLS12,
			},
			DisableKeepAlives: true,
		}
		client := &http.Client{Transport: tr}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("ark vision embedding API failed with status %d: %s", resp.StatusCode, string(bodyBytes))
		}

		var respData arkEmbeddingResponse
		if err := json.Unmarshal(bodyBytes, &respData); err != nil {
			return nil, fmt.Errorf("json unmarshal error: %w, raw body: %s", err, string(bodyBytes))
		}

		var emb []float64
		var errParse error
		if len(respData.Data) > 0 {
			emb, errParse = parseEmbeddingData(respData.Data)
		} else if respData.Result != nil && len(respData.Result.Data) > 0 {
			emb, errParse = parseEmbeddingData(respData.Result.Data)
		} else {
			return nil, fmt.Errorf("no embedding returned in response, raw body: %s", string(bodyBytes))
		}

		if errParse != nil {
			return nil, fmt.Errorf("failed to parse embedding data: %w, raw body: %s", errParse, string(bodyBytes))
		}
		if len(emb) == 0 {
			return nil, fmt.Errorf("parsed embedding is empty, raw body: %s", string(bodyBytes))
		}

		results[idx] = emb
	}

	return results, nil
}

func NewEmbedder(ctx context.Context, config *config.Config) (embedding.Embedder, error) {
	return &visionEmbedder{
		apiKey: config.Embedder.APIKey,
		model:  config.Embedder.Model,
	}, nil
}

func NewEmbeddingServer(embedder embedding.Embedder) EmbeddingServer {
	return &embeddingServer{embedder: embedder}
}

func (e *embeddingServer) Embedding(ctx context.Context, text []string) ([][]float64, error) {
	return e.embedder.EmbedStrings(ctx, text)
}

func (e *embeddingServer) Average(embeddings [][]float64) ([]float64, error) {
	if len(embeddings) == 0 { return nil, fmt.Errorf("no embeddings") }
	dim := len(embeddings[0])
	avg := make([]float64, dim)
	for _, emb := range embeddings {
		for i, v := range emb { avg[i] += v }
	}
	for i := range avg { avg[i] /= float64(len(embeddings)) }
	return avg, nil
}

func (e *embeddingServer) Normalize(embeddings []float64) []float64 {
	mo := 0.
	for _, v := range embeddings { mo += v * v }
	mo = math.Sqrt(mo)
	if mo == 0 { return embeddings }
	for i := range embeddings { embeddings[i] /= mo }
	return embeddings
}
