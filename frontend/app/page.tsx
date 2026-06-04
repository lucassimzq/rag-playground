"use client";

import { useState, useCallback, useRef } from "react";
import { useWebSocket, WSEvent } from "@/hooks/useWebSocket";
import { PipelineStage, StageState } from "@/components/PipelineStage";
import { CandidateCard, Candidate } from "@/components/CandidateCard";
import { AnswerStream } from "@/components/AnswerStream";
import { EmbedVisual } from "@/components/EmbedVisual";
import { SemanticMap } from "@/components/SemanticMap";
import { submitQuery, getWsUrl } from "@/lib/api";

const EXAMPLE_QUERIES = [
  "Find me a backend engineer with fintech experience",
  "ML engineer with healthcare background",
  "Engineering manager who has led large teams",
  "Frontend engineer with strong design sensibility",
  "DevOps engineer experienced with Kubernetes",
];

type EmbeddingData = { queryText: string; dimensions: number; previewVector: number[] };
type SearchData = { results: Candidate[] };
type ContextData = { promptPreview: string; tokenEstimate: number };
type GeneratingData = { totalTokens: number };

type Stage<T> = {
  state: StageState;
  data?: T;
  errorMsg?: string;
};

type PipelineState = {
  embedding: Stage<EmbeddingData>;
  search: Stage<SearchData>;
  context: Stage<ContextData>;
  generating: Stage<GeneratingData>;
};

const IDLE_PIPELINE: PipelineState = {
  embedding:  { state: "idle" },
  search:     { state: "idle" },
  context:    { state: "idle" },
  generating: { state: "idle" },
};

export default function Home() {
  const [query, setQuery] = useState("");
  const [sessionId, setSessionId] = useState<string | null>(null);
  const [wsUrl, setWsUrl] = useState<string | null>(null);
  const [pipeline, setPipeline] = useState<PipelineState>(IDLE_PIPELINE);
  const [answer, setAnswer] = useState("");
  const [streaming, setStreaming] = useState(false);
  const [running, setRunning] = useState(false);
  const wsReadyRef = useRef<(() => Promise<void>) | null>(null);

  const handleMessage = useCallback((evt: WSEvent) => {
    const { event, data } = evt;

    if (event === "stage.embedding.complete") {
      const d = data as unknown as EmbeddingData;
      setPipeline((p) => ({
        ...p,
        embedding: { state: "complete", data: d },
        search: { state: "active" },
      }));
    } else if (event === "stage.search.complete") {
      const d = data as unknown as SearchData;
      setPipeline((p) => ({
        ...p,
        search: { state: "complete", data: d },
        context: { state: "active" },
      }));
    } else if (event === "stage.context.complete") {
      const d = data as unknown as ContextData;
      setPipeline((p) => ({
        ...p,
        context: { state: "complete", data: d },
      }));
    } else if (event === "stage.generating.start") {
      setStreaming(true);
      setPipeline((p) => ({
        ...p,
        generating: { state: "active" },
      }));
    } else if (event === "stage.token") {
      const token = (data as { token: string }).token;
      setAnswer((a) => a + token);
    } else if (event === "stage.generating.complete") {
      const d = data as unknown as GeneratingData;
      setStreaming(false);
      setRunning(false);
      setPipeline((p) => ({
        ...p,
        generating: { state: "complete", data: d },
      }));
    } else if (event === "stage.error") {
      const { stage, message } = data as { stage: string; message: string };
      setStreaming(false);
      setRunning(false);
      setPipeline((p) => ({
        ...p,
        [stage]: { state: "error", errorMsg: message },
      }));
    }
  }, []);

  const { waitForOpen } = useWebSocket(wsUrl, handleMessage);

  const handleSubmit = useCallback(async (q: string) => {
    if (!q.trim() || running) return;

    const sid = crypto.randomUUID();
    setSessionId(sid);
    setAnswer("");
    setStreaming(false);
    setRunning(true);
    setPipeline({ ...IDLE_PIPELINE, embedding: { state: "active" } });

    const url = getWsUrl(sid);
    setWsUrl(url);

    // Give React one tick to mount the WS, then wait for open
    await new Promise((r) => setTimeout(r, 50));

    try {
      await waitForOpen();
      await submitQuery(sid, q.trim());
    } catch (err) {
      console.error(err);
      setRunning(false);
      setPipeline((p) => ({
        ...p,
        embedding: { state: "error", errorMsg: "Failed to connect. Is the backend running?" },
      }));
    }
  }, [running, waitForOpen]);

  const isAnythingRunning = running;

  return (
    <>
      <div className="scanlines" />

      {/* Nav */}
      <nav style={{
        position: "sticky",
        top: 0,
        zIndex: 100,
        borderBottom: "1px solid var(--border)",
        background: "rgba(10,10,12,0.9)",
        backdropFilter: "blur(12px)",
        WebkitBackdropFilter: "blur(12px)",
      }}>
        <div className="container" style={{ display: "flex", alignItems: "center", justifyContent: "space-between", height: 48 }}>
          <span style={{ fontSize: 13, color: "var(--text-3)", letterSpacing: "0.01em" }}>
            <span style={{ color: "var(--accent)" }}>~</span>/rag-playground
          </span>
          <a
            href="https://lucascodes.dev"
            className="nav-link"
            style={{ fontSize: 12 }}
          >
            ← portfolio
          </a>
        </div>
      </nav>

      <main className="container" style={{ paddingTop: 48, paddingBottom: 80 }}>

        {/* Header */}
        <div style={{ marginBottom: 40 }}>
          <div style={{ fontSize: 12, color: "var(--text-3)", marginBottom: 8, letterSpacing: "0.04em" }}>
            <span style={{ color: "var(--accent)" }}>→</span> talent-search --engine rag
          </div>
          <h1 style={{ fontSize: 26, fontWeight: 600, letterSpacing: "-0.02em", marginBottom: 8, lineHeight: 1.2 }}>
            Talent Search
          </h1>
          <p style={{ fontSize: 13, color: "var(--text-2)", maxWidth: 520, lineHeight: 1.7 }}>
            Type a recruiter query and watch the full RAG pipeline execute in real time —
            embedding → vector search → context assembly → LLM generation.
          </p>
        </div>

        {/* Query input */}
        <div
          style={{
            border: "1px solid var(--border)",
            borderRadius: 4,
            padding: "12px 16px",
            background: "var(--bg-card)",
            display: "flex",
            alignItems: "center",
            gap: 10,
            marginBottom: 12,
            transition: "border-color 0.2s",
          }}
          onFocus={(e) => (e.currentTarget.style.borderColor = "var(--accent-border)")}
          onBlur={(e) => (e.currentTarget.style.borderColor = "var(--border)")}
        >
          <span style={{ color: "var(--accent)", flexShrink: 0, fontSize: 13 }}>→</span>
          <input
            className="query-input"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && handleSubmit(query)}
            placeholder="find me a backend engineer with fintech experience"
            disabled={isAnythingRunning}
          />
          <button
            onClick={() => handleSubmit(query)}
            disabled={isAnythingRunning || !query.trim()}
            style={{
              flexShrink: 0,
              padding: "4px 14px",
              fontSize: 12,
              fontFamily: "var(--font)",
              background: isAnythingRunning || !query.trim() ? "transparent" : "var(--accent-dim)",
              border: `1px solid ${isAnythingRunning || !query.trim() ? "var(--border)" : "var(--accent-border)"}`,
              color: isAnythingRunning || !query.trim() ? "var(--text-3)" : "var(--accent)",
              borderRadius: 3,
              cursor: isAnythingRunning || !query.trim() ? "not-allowed" : "pointer",
              transition: "all 0.2s",
            }}
          >
            {isAnythingRunning ? "running..." : "search"}
          </button>
        </div>

        {/* Example chips */}
        <div style={{ display: "flex", flexWrap: "wrap", gap: 8, marginBottom: 48 }}>
          {EXAMPLE_QUERIES.map((q) => (
            <button
              key={q}
              className="chip"
              onClick={() => { setQuery(q); handleSubmit(q); }}
              disabled={isAnythingRunning}
              style={{ opacity: isAnythingRunning ? 0.5 : 1, cursor: isAnythingRunning ? "not-allowed" : "pointer" }}
            >
              {q}
            </button>
          ))}
        </div>

        {/* Pipeline */}
        {pipeline.embedding.state !== "idle" || pipeline.search.state !== "idle" ? (
          <div>
            <div style={{ fontSize: 11, color: "var(--text-3)", letterSpacing: "0.08em", marginBottom: 20 }}>
              PIPELINE
            </div>

            <div style={{ display: "flex", flexDirection: "column", gap: 24 }}>

              {/* Stage 1: Embedding */}
              <PipelineStage
                index={1}
                label="Embed Query"
                state={pipeline.embedding.state}
                summary={pipeline.embedding.data ? `query → ${pipeline.embedding.data.dimensions} numbers` : undefined}
                errorMsg={pipeline.embedding.errorMsg}
              >
                {pipeline.embedding.data && (
                  <EmbedVisual
                    queryText={pipeline.embedding.data.queryText}
                    previewVector={pipeline.embedding.data.previewVector}
                    dimensions={pipeline.embedding.data.dimensions}
                  />
                )}
              </PipelineStage>

              {/* Stage 2: Semantic Search */}
              <PipelineStage
                index={2}
                label="Semantic Search"
                state={pipeline.search.state}
                summary={pipeline.search.data ? `${pipeline.search.data.results.length} closest matches found` : undefined}
                errorMsg={pipeline.search.errorMsg}
              >
                {pipeline.search.data && (
                  <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
                    <SemanticMap
                      queryVector={pipeline.embedding.data?.previewVector ?? []}
                      candidates={pipeline.search.data.results}
                    />
                    <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
                      {pipeline.search.data.results.map((c, i) => (
                        <CandidateCard key={c.profileId} candidate={c} index={i} />
                      ))}
                    </div>
                  </div>
                )}
              </PipelineStage>

              {/* Stage 3: Context Assembly */}
              <PipelineStage
                index={3}
                label="Build Context"
                state={pipeline.context.state}
                summary={pipeline.context.data ? `~${pipeline.context.data.tokenEstimate} tokens assembled` : undefined}
                errorMsg={pipeline.context.errorMsg}
              >
                {pipeline.context.data && (
                  <div
                    style={{
                      fontSize: 12,
                      color: "var(--text-3)",
                      padding: "8px 12px",
                      background: "var(--bg)",
                      border: "1px solid var(--border)",
                      borderRadius: 3,
                      whiteSpace: "pre-wrap",
                      maxHeight: 120,
                      overflow: "hidden",
                      lineHeight: 1.6,
                    }}
                  >
                    {pipeline.context.data.promptPreview}
                  </div>
                )}
              </PipelineStage>

              {/* Stage 4: Generation */}
              <PipelineStage
                index={4}
                label="Generate Answer"
                state={pipeline.generating.state}
                summary={pipeline.generating.data ? `${pipeline.generating.data.totalTokens} tokens generated` : undefined}
                errorMsg={pipeline.generating.errorMsg}
              >
                <AnswerStream text={answer} streaming={streaming} />
              </PipelineStage>

            </div>
          </div>
        ) : null}

      </main>
    </>
  );
}
