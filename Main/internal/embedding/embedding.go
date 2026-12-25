// Package embedding provides a client for generating text embeddings
// using a Hugging Face Text Embeddings Inference (TEI) service.
//
// The client communicates with a TEI server via HTTP and returns
// 768-dimensional float32 vectors suitable for storage in pgvector.
//
// # Quick Start
//
// Start the TEI service with Docker:
//
//	docker run -p 8080:80 \
//	  -e HUGGINGFACE_HUB_CACHE=/data \
//	  -v hf_cache:/data \
//	  ghcr.io/huggingface/text-embeddings-inference:cpu-latest \
//	  --model-id sentence-transformers/paraphrase-multilingual-mpnet-base-v2 \
//	  --port 80
//
// Then use the client:
//
//	client := embedding.NewClient("http://localhost:8080")
//	vec, err := client.EmbedSingle(ctx, "Привет мир")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	// vec is a []float32 of length 768, ready for pgvector
package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Dimensions is the length of the embedding vector produced by the model.
// For sentence-transformers/paraphrase-multilingual-mpnet-base-v2 this is 768.
const Dimensions = 768

// Client is an HTTP client for a TEI (Text Embeddings Inference) server.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new embedding client that connects to the TEI server
// at the given base URL (e.g. "http://localhost:8080" or "http://embeddings:80").
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

// embedRequest is the JSON body sent to the TEI /embed endpoint.
type embedRequest struct {
	Inputs []string `json:"inputs"`
}

// Embed generates embeddings for a batch of texts.
// It returns a slice of vectors, one per input text.
// Each vector has length Dimensions (768).
func (c *Client) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("embedding: no texts provided")
	}

	reqBody := embedRequest{Inputs: texts}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("embedding: marshal request: %w", err)
	}

	url := c.baseURL + "/embed"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("embedding: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedding: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("embedding: server returned %d: %s", resp.StatusCode, string(respBody))
	}

	// TEI returns a flat array of arrays: [[0.1, 0.2, ...], [...]]
	var result [][]float32
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("embedding: decode response: %w", err)
	}

	if len(result) != len(texts) {
		return nil, fmt.Errorf("embedding: expected %d vectors, got %d", len(texts), len(result))
	}

	for i, vec := range result {
		if len(vec) != Dimensions {
			return nil, fmt.Errorf("embedding: vector %d has %d dimensions, expected %d", i, len(vec), Dimensions)
		}
	}

	return result, nil
}

// EmbedSingle generates an embedding for a single text.
// It returns a vector of length Dimensions (768).
func (c *Client) EmbedSingle(ctx context.Context, text string) ([]float32, error) {
	result, err := c.Embed(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	return result[0], nil
}