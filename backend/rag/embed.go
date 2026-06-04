package rag

import (
	"context"

	"encore.app/gemini"
)

type embeddingResult struct {
	vector      []float32
	previewVec  []float32
	dimensions  int
}

func embedQuery(ctx context.Context, client *gemini.Client, query string) (*embeddingResult, error) {
	vec, err := client.Embed(ctx, query)
	if err != nil {
		return nil, err
	}

	preview := vec
	if len(preview) > 8 {
		preview = preview[:8]
	}

	return &embeddingResult{
		vector:     vec,
		previewVec: preview,
		dimensions: len(vec),
	}, nil
}
