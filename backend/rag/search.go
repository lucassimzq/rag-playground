package rag

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"encore.dev/storage/sqldb"
)

var profilesDB = sqldb.Named("profiles")

type Candidate struct {
	ProfileID     string    `json:"profileId"`
	Name          string    `json:"name"`
	Role          string    `json:"role"`
	Industry      string    `json:"industry"`
	YearsExp      int       `json:"yearsExp"`
	Similarity    float64   `json:"similarity"`
	Bio           string    `json:"bio"`
	BioPreview    string    `json:"bioPreview"`
	PreviewVector []float32 `json:"previewVector"`
}

func searchProfiles(ctx context.Context, vec []float32) ([]*Candidate, error) {
	literal := pgvectorLiteral(vec)

	rows, err := profilesDB.Query(ctx, `
		SELECT
			id,
			name,
			role,
			industry,
			years_exp,
			bio,
			1 - (embedding <=> $1::vector) AS similarity,
			embedding::text AS embed_text
		FROM profiles
		WHERE embedding IS NOT NULL
		ORDER BY embedding <=> $1::vector
		LIMIT 5
	`, literal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*Candidate
	for rows.Next() {
		c := &Candidate{}
		var embedText string
		if err := rows.Scan(&c.ProfileID, &c.Name, &c.Role, &c.Industry, &c.YearsExp, &c.Bio, &c.Similarity, &embedText); err != nil {
			return nil, err
		}
		if len(c.Bio) > 120 {
			c.BioPreview = c.Bio[:120] + "..."
		} else {
			c.BioPreview = c.Bio
		}
		c.PreviewVector = parsePreviewVector(embedText, 8)
		results = append(results, c)
	}
	return results, rows.Err()
}

// parsePreviewVector parses the first n values from a pgvector text like "[0.021,-0.134,...]".
func parsePreviewVector(s string, n int) []float32 {
	s = strings.TrimPrefix(strings.TrimSpace(s), "[")
	s = strings.TrimSuffix(s, "]")
	parts := strings.SplitN(s, ",", n+1)
	if len(parts) > n {
		parts = parts[:n]
	}
	out := make([]float32, 0, len(parts))
	for _, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 32)
		if err == nil {
			out = append(out, float32(v))
		}
	}
	return out
}

func pgvectorLiteral(v []float32) string {
	b := make([]byte, 0, len(v)*10)
	b = append(b, '[')
	for i, f := range v {
		if i > 0 {
			b = append(b, ',')
		}
		b = fmt.Appendf(b, "%f", f)
	}
	b = append(b, ']')
	return string(b)
}
