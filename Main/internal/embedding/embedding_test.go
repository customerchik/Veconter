package embedding

import (
	"context"
	"math"
	"os"
	"testing"
)

const testBaseURL = "http://localhost:8080"

// newTestClient returns a client pointed at the local TEI service.
func newTestClient() (*Client, context.Context) {
	return NewClient(testBaseURL), context.Background()
}

// TestMain checks if the TEI service is available before running tests.
func TestMain(m *testing.M) {
	client := NewClient(testBaseURL)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_, err := client.EmbedSingle(ctx, "test")
	if err != nil {
		os.Exit(0) // Skip tests if service is not available.
	}

	os.Exit(m.Run())
}

func TestEmbed_Single(t *testing.T) {
	client, ctx := newTestClient()

	vec, err := client.EmbedSingle(ctx, "Привет мир")
	if err != nil {
		t.Fatalf("EmbedSingle failed: %v", err)
	}

	if len(vec) != Dimensions {
		t.Errorf("expected %d dimensions, got %d", Dimensions, len(vec))
	}

	for _, v := range vec {
		if v != 0 {
			return // vector is not all zeros
		}
	}
	t.Error("embedding is all zeros")
}

func TestEmbed_Batch(t *testing.T) {
	client, ctx := newTestClient()

	texts := []string{"Первая статья", "Вторая статья", "Третья статья"}

	vectors, err := client.Embed(ctx, texts)
	if err != nil {
		t.Fatalf("Embed failed: %v", err)
	}

	if len(vectors) != len(texts) {
		t.Errorf("expected %d vectors, got %d", len(texts), len(vectors))
	}

	for i, vec := range vectors {
		if len(vec) != Dimensions {
			t.Errorf("vector %d has %d dimensions, expected %d", i, len(vec), Dimensions)
		}
	}
}

func TestEmbed_Deterministic(t *testing.T) {
	client, ctx := newTestClient()
	text := "Тест детерминизма"

	vec1, err := client.EmbedSingle(ctx, text)
	if err != nil {
		t.Fatalf("first EmbedSingle failed: %v", err)
	}

	vec2, err := client.EmbedSingle(ctx, text)
	if err != nil {
		t.Fatalf("second EmbedSingle failed: %v", err)
	}

	for i := range vec1 {
		if diff := vec1[i] - vec2[i]; diff > 1e-5 || diff < -1e-5 {
			t.Errorf("embeddings differ at index %d: %f vs %f", i, vec1[i], vec2[i])
		}
	}
}

func TestEmbed_Normalized(t *testing.T) {
	client, ctx := newTestClient()

	vec, err := client.EmbedSingle(ctx, "Проверка нормализации")
	if err != nil {
		t.Fatalf("EmbedSingle failed: %v", err)
	}

	if norm := l2Norm(vec); math.Abs(norm-1.0) > 0.1 {
		t.Errorf("L2 norm is %f, expected ≈ 1.0", norm)
	}
}

func TestEmbed_Similarity(t *testing.T) {
	client, ctx := newTestClient()

	vec1 := embedOrFail(t, client, ctx, "Москва столица России")
	vec2 := embedOrFail(t, client, ctx, "Столица России это Москва")
	vec3 := embedOrFail(t, client, ctx, "Сегодня отличная погода в Париже")

	sim12 := cosineSimilarity(vec1, vec2)
	sim13 := cosineSimilarity(vec1, vec3)

	if sim12 <= sim13 {
		t.Errorf("expected similarity(text1, text2)=%f > similarity(text1, text3)=%f", sim12, sim13)
	}

	if sim12 < 0.5 {
		t.Errorf("expected similarity between similar texts to be > 0.5, got %f", sim12)
	}
}

func TestEmbed_EmptyInput(t *testing.T) {
	client, ctx := newTestClient()

	_, err := client.Embed(ctx, nil)
	if err == nil {
		t.Error("expected error for empty input, got nil")
	}
}

// embedOrFail is a helper that embeds a single text and fails the test on error.
func embedOrFail(t *testing.T, client *Client, ctx context.Context, text string) []float32 {
	t.Helper()
	vec, err := client.EmbedSingle(ctx, text)
	if err != nil {
		t.Fatalf("EmbedSingle(%q) failed: %v", text, err)
	}
	return vec
}

// l2Norm computes the L2 (Euclidean) norm of a vector.
func l2Norm(v []float32) float64 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	return math.Sqrt(sum)
}

// cosineSimilarity computes the cosine similarity between two vectors.
func cosineSimilarity(a, b []float32) float64 {
	var dot, normA, normB float64
	for i := range a {
		ai, bi := float64(a[i]), float64(b[i])
		dot += ai * bi
		normA += ai * ai
		normB += bi * bi
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}