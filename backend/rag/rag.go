package rag

import (
	"context"
	"strings"
	"time"

	"encore.app/gemini"
	"encore.app/ws"
	"encore.dev/beta/errs"
	"encore.dev/rlog"
)

//encore:service
type Service struct {
	gemini *gemini.Client
}

func initService() (*Service, error) {
	return &Service{gemini: gemini.NewClient()}, nil
}

type QueryRequest struct {
	SessionID string `json:"sessionId"`
	Query     string `json:"query"`
}

//encore:api public method=POST path=/query
func (s *Service) Query(ctx context.Context, req *QueryRequest) error {
	if req.SessionID == "" || req.Query == "" {
		return &errs.Error{Code: errs.InvalidArgument, Message: "sessionId and query are required"}
	}

	go s.runPipeline(req.SessionID, req.Query)

	return nil
}

func (s *Service) runPipeline(sessionID, query string) {
	ctx := context.Background()

	sendError := func(stage, msg string) {
		ws.Broadcast(sessionID, "stage.error", map[string]string{
			"stage":   stage,
			"message": msg,
		})
	}

	// Stage 1: Embed query
	embedding, err := embedQuery(ctx, s.gemini, query)
	if err != nil {
		rlog.Error("embed query failed", "err", err)
		msg := "Failed to generate embedding."
		if isRateLimit(err) {
			msg = "Gemini API rate limit exceeded. Please try again in a moment."
		}
		sendError("embedding", msg)
		return
	}

	previewFloats := make([]float64, len(embedding.previewVec))
	for i, f := range embedding.previewVec {
		previewFloats[i] = float64(f)
	}
	ws.Broadcast(sessionID, "stage.embedding.complete", map[string]any{
		"queryText":     query,
		"dimensions":    embedding.dimensions,
		"previewVector": previewFloats,
	})
	time.Sleep(5 * time.Second)

	// Stage 2: Vector search
	candidates, err := searchProfiles(ctx, embedding.vector)
	if err != nil {
		sendError("search", "Vector search failed.")
		return
	}

	type candidateResult struct {
		ProfileID     string    `json:"profileId"`
		Name          string    `json:"name"`
		Role          string    `json:"role"`
		Industry      string    `json:"industry"`
		YearsExp      int       `json:"yearsExp"`
		Similarity    float64   `json:"similarity"`
		BioPreview    string    `json:"bioPreview"`
		PreviewVector []float32 `json:"previewVector"`
	}
	results := make([]candidateResult, len(candidates))
	for i, c := range candidates {
		results[i] = candidateResult{
			ProfileID:     c.ProfileID,
			Name:          c.Name,
			Role:          c.Role,
			Industry:      c.Industry,
			YearsExp:      c.YearsExp,
			Similarity:    c.Similarity,
			BioPreview:    c.BioPreview,
			PreviewVector: c.PreviewVector,
		}
	}
	ws.Broadcast(sessionID, "stage.search.complete", map[string]any{
		"results": results,
	})
	time.Sleep(5 * time.Second)

	// Stage 3: Build context
	contextText, tokenEstimate := buildContext(candidates)
	prompt := buildPrompt(query, contextText)

	promptPreview := prompt
	if len(promptPreview) > 500 {
		promptPreview = promptPreview[:500] + "..."
	}
	ws.Broadcast(sessionID, "stage.context.complete", map[string]any{
		"promptPreview": promptPreview,
		"tokenEstimate": tokenEstimate,
	})
	time.Sleep(5 * time.Second)

	// Stage 4: Generate answer
	ws.Broadcast(sessionID, "stage.generating.start", map[string]any{})

	totalTokens, err := streamGeneration(ctx, s.gemini, sessionID, prompt)
	if err != nil {
		msg := "Generation failed."
		if isRateLimit(err) {
			msg = "Gemini API rate limit exceeded. Please try again in a moment."
		}
		sendError("generating", msg)
		return
	}

	ws.Broadcast(sessionID, "stage.generating.complete", map[string]any{
		"totalTokens": totalTokens,
	})
}

func isRateLimit(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "RESOURCE_EXHAUSTED")
}
