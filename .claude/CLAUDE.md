# CLAUDE.md — rag-playground

A visual, educational demo showing how Retrieval Augmented Generation (RAG) works end to end.
Framed as a talent search tool — users type a natural language query like "find me a backend engineer with fintech experience" and watch the full RAG pipeline execute in real time, step by step.

Built as a portfolio project to demonstrate vector embeddings, semantic search with pgvector, and LLM response generation with Gemini.

---

## The Concept

Most people have no idea what happens between "you type a question" and "the AI gives a smart answer."
RAG is the answer to that — and this project makes every step of that pipeline visible.

The demo is framed as a recruiter tool: 50 seeded candidate profiles across random industries and experience levels. User types a natural language query. The pipeline lights up stage by stage showing exactly how the right candidates get found and why.

---

## Project Overview

- 50 candidate profiles are seeded into PostgreSQL with precomputed vector embeddings
- User types a natural language recruiter query
- The backend runs the full RAG pipeline and fires WebSocket events at each stage
- The frontend visualizes each pipeline stage lighting up in sequence with real data
- The LLM answer streams back word by word into the UI
- Users see similarity scores per candidate, which chunks were selected, and why the answer looks the way it does

---

## Tech Stack

| Layer | Choice |
|---|---|
| Backend | Go + Encore framework |
| Embeddings + Completion | Google Gemini API (free tier) |
| Vector Search | PostgreSQL + pgvector extension |
| Database | PostgreSQL via Encore |
| Frontend | Next.js (App Router) |
| Realtime | WebSocket via Encore raw endpoint + SSE for streaming |
| Styling | Tailwind CSS |
| Backend Deployment | Encore Cloud |
| Frontend Deployment | Vercel |

---

## Project Structure

```
rag-playground/
├── backend/
│   ├── encore.app
│   ├── profiles/
│   │   ├── profiles.go           ← GET /profiles, GET /profiles/:id
│   │   ├── db.go                 ← Encore SQLDatabase declaration
│   │   ├── seed.go               ← Seed 50 profiles on first run
│   │   └── migrations/
│   │       └── 1_create_tables.up.sql
│   ├── rag/
│   │   ├── rag.go                ← POST /query, orchestrates full pipeline
│   │   ├── embed.go              ← Gemini embedding generation
│   │   ├── search.go             ← pgvector similarity search
│   │   └── generate.go           ← Gemini completion with streaming
│   ├── ws/
│   │   ├── ws.go                 ← Raw WebSocket endpoint
│   │   └── hub.go                ← Connection hub, broadcast pipeline events
│   └── gemini/
│       └── client.go             ← Shared Gemini API client
├── frontend/
│   ├── app/
│   │   └── page.tsx              ← Main page, query input + pipeline view
│   ├── components/
│   │   ├── QueryInput.tsx         ← Search bar with example queries
│   │   ├── PipelineView.tsx       ← All pipeline stages in sequence
│   │   ├── PipelineStage.tsx      ← Individual stage card with state
│   │   ├── CandidateCard.tsx      ← Profile card with similarity score
│   │   └── AnswerStream.tsx       ← Streaming LLM response display
│   ├── hooks/
│   │   └── useWebSocket.ts        ← WS connection, dispatches pipeline events
│   └── lib/
│       └── api.ts                 ← REST calls to backend
├── CLAUDE.md
└── README.md
```

---

## Database Schema

```sql
-- profiles/migrations/1_create_tables.up.sql

CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS profiles (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    role        TEXT NOT NULL,
    industry    TEXT NOT NULL,
    years_exp   INTEGER NOT NULL,
    bio         TEXT NOT NULL,       -- full profile description
    embedding   vector(768),         -- Gemini embedding-004 outputs 768 dimensions
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS profiles_embedding_idx
    ON profiles
    USING hnsw (embedding vector_cosine_ops);
```

The HNSW index makes similarity search fast even as the dataset grows.

---

## Seed Data (profiles/seed.go)

Generate 50 profiles on first run if the table is empty.
Profiles should be varied across:

Industries: Software, Finance, Healthcare, E-commerce, Education, Logistics, Gaming, Cybersecurity, Media, Consulting

Roles: Software Engineer, Data Engineer, DevOps Engineer, Product Manager, Data Scientist, Frontend Engineer, Backend Engineer, Full Stack Engineer, Engineering Manager, Security Engineer

Experience: 1 to 15 years

Each profile bio should be 3 to 4 sentences describing their background, stack, notable achievements and what they are looking for. Write them to sound like real LinkedIn summaries.

Example profiles:

```
Name: Sarah Chen
Role: Senior Backend Engineer
Industry: Fintech
Years: 8
Bio: "Senior backend engineer with 8 years building payment infrastructure at scale.
Proficient in Go and Java with deep expertise in event driven systems and distributed
transactions. Previously at Stripe where she led the team that reduced payment failure
rates by 23%. Currently looking for staff level opportunities in fintech or crypto."

Name: Marcus Webb
Role: Data Scientist
Industry: Healthcare
Years: 5
Bio: "Data scientist specializing in predictive models for patient outcomes and hospital
resource planning. Works primarily in Python with sklearn and PyTorch. Built a readmission
risk model at his current role that saved the hospital group an estimated $2M annually.
Open to senior IC or team lead roles in health tech or biotech."
```

After inserting all 50 profiles, generate and store embeddings for each one by calling the Gemini embed endpoint. Store the resulting vector in the embedding column.

Only seed once — check if profiles table is empty before running.

---

## Gemini API Setup

1. Go to https://aistudio.google.com and generate a free API key
2. Set as an Encore secret:

```bash
encore secret set --type=production,development GEMINI_API_KEY
```

### Embedding model
Use `text-embedding-004` — outputs 768 dimensions, free tier.

```go
// gemini/client.go
const EmbedModel = "text-embedding-004"
const GenerateModel = "gemini-2.5-flash"
```

### Generating an embedding

```go
func (c *Client) Embed(ctx context.Context, text string) ([]float32, error) {
    // POST https://generativelanguage.googleapis.com/v1beta/models/text-embedding-004:embedContent
    // Body: { "content": { "parts": [{ "text": text }] } }
    // Returns: { "embedding": { "values": [...768 floats] } }
}
```

### Streaming completion

```go
func (c *Client) GenerateStream(ctx context.Context, prompt string, out chan<- string) error {
    // POST https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:streamGenerateContent?alt=sse
    // Read SSE stream, parse each chunk, send text delta to out channel
}
```

---

## The Full RAG Pipeline

```
User types: "find me a backend engineer with fintech experience"

Stage 1 — Embed Query
    Gemini text-embedding-004 converts the query to a 768-dim vector
    → fire WebSocket event: stage.embedding.complete

Stage 2 — Vector Search
    pgvector cosine similarity search against profiles.embedding
    Top 5 results returned with similarity scores (0.0 to 1.0)
    → fire WebSocket event: stage.search.complete (includes candidates + scores)

Stage 3 — Context Assembly
    Top 5 profile bios assembled into a prompt context block
    → fire WebSocket event: stage.context.complete (shows which chunks selected)

Stage 4 — LLM Generation
    Gemini 1.5 Flash generates answer using retrieved context
    Answer streams back token by token via WebSocket
    → fire WebSocket event: stage.generating.start
    → fire WebSocket event: stage.token (one per token, for streaming display)
    → fire WebSocket event: stage.generating.complete
```

---

## API Endpoints

### POST /query
Accepts the user query, runs full RAG pipeline asynchronously, fires WebSocket events at each stage.

**Request:**
```json
{
  "sessionId": "uuid",
  "query": "find me a backend engineer with fintech experience"
}
```

**Response:** 202 Accepted immediately. All results arrive via WebSocket.

---

### GET /profiles
Returns all 50 profiles without embeddings (for browsing/display).

---

### GET /profiles/:id
Returns a single profile in full.

---

### GET /ws
Raw WebSocket endpoint. Client passes sessionId as query param.
All pipeline events for that session are sent to the connected client.

---

## WebSocket Events (Backend → Frontend)

All events use this envelope:

```json
{
  "event": "stage.embedding.complete | stage.search.complete | stage.context.complete | stage.generating.start | stage.token | stage.generating.complete | stage.error",
  "sessionId": "uuid",
  "data": { }
}
```

### stage.embedding.complete
```json
{
  "event": "stage.embedding.complete",
  "data": {
    "queryText": "find me a backend engineer with fintech experience",
    "dimensions": 768,
    "previewVector": [0.021, -0.134, 0.087, "..."]   // first 8 values only for display
  }
}
```

### stage.search.complete
```json
{
  "event": "stage.search.complete",
  "data": {
    "results": [
      {
        "profileId": "uuid",
        "name": "Sarah Chen",
        "role": "Senior Backend Engineer",
        "industry": "Fintech",
        "yearsExp": 8,
        "similarity": 0.921,
        "bioPreview": "Senior backend engineer with 8 years building payment infrastructure..."
      }
    ]
  }
}
```

### stage.context.complete
```json
{
  "event": "stage.context.complete",
  "data": {
    "promptPreview": "Based on the following candidate profiles:\n\n1. Sarah Chen...",
    "tokenEstimate": 820
  }
}
```

### stage.token
```json
{
  "event": "stage.token",
  "data": { "token": "Sarah" }
}
```

### stage.generating.complete
```json
{
  "event": "stage.generating.complete",
  "data": {
    "totalTokens": 312
  }
}
```

### stage.error
```json
{
  "event": "stage.error",
  "data": {
    "stage": "embedding",
    "message": "Gemini API rate limit exceeded. Please try again."
  }
}
```

---

## Frontend UI Spec

### Layout
```
┌──────────────────────────────────────────────────────────────┐
│  rag-playground          Talent Search powered by RAG        │
├──────────────────────────────────────────────────────────────┤
│  [ find me a backend engineer with fintech experience    🔍] │
│    Try: "ML engineer with healthcare background"             │
│         "engineering manager with startup experience"        │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  PIPELINE                                                    │
│                                                              │
│  ① Embedding Query        ✓  768 dimensions generated        │
│     [0.021, -0.134, 0.087, 0.203 ...]                       │
│                                                              │
│  ② Semantic Search        ✓  5 candidates retrieved          │
│  ┌─────────────────────────────────────────────────────┐    │
│  │ Sarah Chen · Backend Engineer · Fintech  92.1% match│    │
│  │ Marcus Webb · Data Scientist · Healthcare 78.3% match│   │
│  │ ...                                                  │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                              │
│  ③ Building Context       ✓  ~820 tokens assembled           │
│                                                              │
│  ④ Generating Answer      ▌  streaming...                    │
│  ┌─────────────────────────────────────────────────────┐    │
│  │ Based on the profiles retrieved, the strongest match │    │
│  │ is Sarah Chen, a senior backend engineer with 8      │    │
│  │ years in fintech...  ▌                               │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

### Pipeline Stage States

```
IDLE
① Embedding Query          ○ waiting

ACTIVE
① Embedding Query          ⟳ generating...   ← amber, pulsing

COMPLETE
① Embedding Query          ✓ 768 dimensions  ← green, data shown below

ERROR
① Embedding Query          ✗ Rate limit hit  ← red, retry button
```

### Example Queries (shown as chips below search bar)
- "Find me a backend engineer with fintech experience"
- "ML engineer with healthcare background"
- "Engineering manager who has led teams of 10 or more"
- "Frontend engineer with strong design sensibility"
- "DevOps engineer experienced with Kubernetes and cloud infra"

---

## Prompt Template (rag/generate.go)

```
You are a talent search assistant. Based only on the candidate profiles provided below,
answer the recruiter's query. Be specific about which candidates match and why.
If no candidates are a strong match, say so honestly.

Recruiter query: {query}

Candidate profiles:
{context}

Provide a clear, concise recommendation. Lead with the strongest match and explain why.
```

---

## Vector Search Query (rag/search.go)

```sql
SELECT
    id,
    name,
    role,
    industry,
    years_exp,
    bio,
    1 - (embedding <=> $1::vector) AS similarity
FROM profiles
ORDER BY embedding <=> $1::vector
LIMIT 5;
```

The `<=>` operator is cosine distance. Subtract from 1 to get cosine similarity (higher = more similar).

---

## Session Management

Each query gets a UUID sessionId generated on the frontend before the POST /query call.
The WebSocket connection registers under that sessionId.
Sessions are ephemeral — no persistence needed, hub cleans up on disconnect.

---

## Environment Variables

```env
# backend — Encore secrets
GEMINI_API_KEY=your-gemini-api-key

# frontend — Vercel environment variables
NEXT_PUBLIC_API_URL=https://staging-rag-playground-xxxx.encr.app
NEXT_PUBLIC_WS_URL=wss://staging-rag-playground-xxxx.encr.app
```

---

## Deployment

### Backend → Encore Cloud
```bash
git remote add encore encore://rag-playground-xxxx
git push encore main
```

Set root directory to `backend/` in Encore Cloud dashboard → Settings → General.
Set GEMINI_API_KEY via `encore secret set`.

Encore Cloud provisions PostgreSQL automatically. Enable the pgvector extension via migration — the `CREATE EXTENSION IF NOT EXISTS vector` in the migration file handles this.

### Frontend → Vercel
Connect GitHub repo, set root directory to `frontend/`, add environment variables.

### Subdomain
`rag-playground.lucascodes.dev` → Vercel frontend

---

## Implementation Notes for Claude Code

- Run the seed function on app startup if profiles table is empty — wrap in a check so it never runs twice
- Embedding 50 profiles on first seed will make 50 API calls to Gemini — add a small sleep between calls (100ms) to avoid hitting rate limits on the free tier
- pgvector must be enabled via migration before any vector column operations — the CREATE EXTENSION line in the migration handles this but Encore Cloud must support the extension. If it does not, store embeddings as a float array and do similarity math in Go as a fallback
- WebSocket hub for RAG uses sessionId as the key (not jobId like webhook-playground) since each query is its own isolated session
- Stream tokens from Gemini via SSE, forward each token as a stage.token WebSocket event to the frontend — do not buffer the full response before sending
- The vector preview shown in stage 1 should only show the first 8 dimensions — sending 768 floats over WebSocket on every query is wasteful
- sessionId should be generated on the frontend with crypto.randomUUID() before calling POST /query, then passed as the WebSocket query param simultaneously
- Connect WebSocket before firing POST /query to avoid missing early events
- Gemini free tier has a limit of 15 requests per minute — show a friendly error via stage.error if this is hit rather than crashing silently
- Use cosine similarity not L2 distance for text embeddings — cosine handles different text lengths better

---

## What This Project Demonstrates

- Full RAG pipeline implementation from scratch in Go
- Vector embeddings with Google Gemini text-embedding-004
- Semantic search using pgvector with HNSW indexing on PostgreSQL
- LLM response streaming via SSE forwarded through WebSocket
- The difference between keyword search and semantic search (visually obvious from the similarity scores)
- Session based WebSocket architecture
- Encore framework with pgvector migration and secrets management
