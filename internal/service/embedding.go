package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"advert-query/internal/models"
)

// Embedder fetches text embeddings from OpenRouter.
type Embedder struct {
	apiKey      string
	model       string
	url         string
	dimensions  int
	client      *http.Client
}

func NewEmbedder(client *http.Client, dimensions int) *Embedder {
	return &Embedder{
		apiKey:     os.Getenv("OPENROUTER_KEY"),
		model:      os.Getenv("EMBEDDING_MODEL"),
		url:        os.Getenv("OPENROUTER_EMBEDDING_URL"),
		dimensions: dimensions,
		client:     client,
	}
}

func (e *Embedder) EmbedText(text string) ([]float32, error) {
	if e.apiKey == "" {
		return nil, fmt.Errorf("OPENROUTER_KEY not set")
	}
	if e.model == "" {
		return nil, fmt.Errorf("EMBEDDING_MODEL not set")
	}
	if e.url == "" {
		return nil, fmt.Errorf("OPENROUTER_EMBEDDING_URL not set")
	}

	payload := map[string]interface{}{
		"model": e.model,
		"input": text,
	}
	if e.dimensions > 0 {
		payload["dimensions"] = e.dimensions
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, e.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var parsed models.OpenRouterEmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}

	if len(parsed.Data) == 0 {
		return nil, fmt.Errorf("empty embedding response")
	}
	return parsed.Data[0].Embedding, nil
}
