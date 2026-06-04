package rag

import (
	"context"
	"fmt"
	"strings"

	"encore.app/gemini"
	"encore.app/ws"
)

const promptTemplate = `You are a talent search assistant. Based only on the candidate profiles provided below, answer the recruiter's query. Be specific about which candidates match and why. If no candidates are a strong match, say so honestly.

Recruiter query: %s

Candidate profiles:
%s

Provide a clear, concise recommendation. Lead with the strongest match and explain why.`

func buildContext(candidates []*Candidate) (string, int) {
	var sb strings.Builder
	for i, c := range candidates {
		fmt.Fprintf(&sb, "%d. %s — %s, %s (%d years)\n%s\n\n",
			i+1, c.Name, c.Role, c.Industry, c.YearsExp, c.Bio)
	}
	context := sb.String()
	tokenEstimate := len(strings.Fields(context)) * 4 / 3
	return context, tokenEstimate
}

func buildPrompt(query, context string) string {
	return fmt.Sprintf(promptTemplate, query, context)
}

func streamGeneration(ctx context.Context, client *gemini.Client, sessionID, prompt string) (int, error) {
	tokens := make(chan string, 32)
	errc := make(chan error, 1)

	go func() {
		errc <- client.GenerateStream(ctx, prompt, tokens)
		close(tokens)
	}()

	totalTokens := 0
	for token := range tokens {
		totalTokens += len(strings.Fields(token))
		if err := ws.Broadcast(sessionID, "stage.token", map[string]string{"token": token}); err != nil {
			return totalTokens, err
		}
	}

	return totalTokens, <-errc
}
