"use client";

import { useEffect, useState } from "react";

type Props = {
  queryText: string;
  previewVector: number[];
  dimensions: number;
};

const WORD_EXAMPLES = [
  { word: "engineer",  score: 1.00, note: "exact" },
  { word: "developer", score: 0.91, note: "near-synonym" },
  { word: "software",  score: 0.79, note: "closely related" },
  { word: "manager",   score: 0.61, note: "same field" },
  { word: "finance",   score: 0.38, note: "different concept" },
  { word: "cooking",   score: 0.09, note: "unrelated" },
];

export function EmbedVisual({ queryText, previewVector, dimensions }: Props) {
  const words = queryText.trim().split(/\s+/);
  const [revealedWords, setRevealedWords] = useState(0);
  const [showVector, setShowVector] = useState(false);

  useEffect(() => {
    setRevealedWords(0);
    setShowVector(false);
    let i = 0;
    const iv = setInterval(() => {
      i++;
      setRevealedWords(i);
      if (i >= words.length) {
        clearInterval(iv);
        setTimeout(() => setShowVector(true), 400);
      }
    }, 220);
    return () => clearInterval(iv);
  }, [queryText]);

  const wordValues = words.map((_, i) =>
    previewVector[i % previewVector.length] ?? 0
  );

  return (
    <div style={{ fontSize: 12, lineHeight: 2 }}>
      <p style={{ color: "var(--text-3)", marginBottom: 12, fontSize: 11, letterSpacing: "0.04em" }}>
        EACH WORD IS MAPPED TO A NUMBER THAT CAPTURES ITS MEANING
      </p>

      {/* Word → number rows */}
      <div style={{ display: "flex", flexDirection: "column", gap: 4, marginBottom: 16 }}>
        {words.map((word, i) => {
          const revealed = i < revealedWords;
          return (
            <div
              key={i}
              style={{
                display: "flex",
                alignItems: "center",
                gap: 12,
                opacity: revealed ? 1 : 0.2,
                transition: "opacity 0.3s ease",
              }}
            >
              <span
                style={{
                  display: "inline-block",
                  padding: "2px 8px",
                  background: revealed ? "var(--accent-dim)" : "transparent",
                  border: `1px solid ${revealed ? "var(--accent-border)" : "var(--border)"}`,
                  borderRadius: 3,
                  color: revealed ? "var(--accent)" : "var(--text-3)",
                  fontWeight: 500,
                  minWidth: 100,
                  transition: "all 0.3s ease",
                }}
              >
                {word}
              </span>
              <span style={{ color: "var(--text-3)" }}>→</span>
              <span style={{ color: revealed ? "var(--text-2)" : "var(--text-3)", fontVariantNumeric: "tabular-nums", minWidth: 60, transition: "color 0.3s" }}>
                {revealed ? wordValues[i].toFixed(4) : "· · · ·"}
              </span>
              {i === 0 && revealed && (
                <span style={{ color: "var(--text-3)", fontSize: 11 }}>
                  + {dimensions - 1} more numbers...
                </span>
              )}
            </div>
          );
        })}
      </div>

      {/* Collapsed vector preview */}
      {showVector && (
        <div className="fade-up">
          <p style={{ color: "var(--text-3)", fontSize: 11, letterSpacing: "0.04em", marginBottom: 6 }}>
            COMBINED INTO {dimensions} NUMBERS (SHOWING FIRST 8)
          </p>
          <div
            style={{
              padding: "8px 12px",
              background: "var(--bg)",
              border: "1px solid var(--border)",
              borderRadius: 3,
              color: "var(--text-3)",
              letterSpacing: "0.02em",
            }}
          >
            [{previewVector.map((v) => v.toFixed(4)).join(",  ")} ...]
          </div>

          {/* Word similarity examples */}
          <div style={{ marginTop: 20 }}>
            <p style={{ color: "var(--text-3)", fontSize: 11, letterSpacing: "0.04em", marginBottom: 10 }}>
              WHY THIS MATTERS — SIMILAR WORDS GET SIMILAR SCORES
            </p>
            <p style={{ color: "var(--text-3)", fontSize: 11, marginBottom: 12, lineHeight: 1.6 }}>
              If your query contains <span style={{ color: "var(--accent)" }}>&quot;engineer&quot;</span>, here&apos;s how semantically close other words are to it:
            </p>
            <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
              {WORD_EXAMPLES.map(({ word, score, note }) => {
                const barWidth = `${score * 100}%`;
                const color = score >= 0.8 ? "var(--accent)" : score >= 0.5 ? "var(--amber)" : "var(--text-3)";
                return (
                  <div key={word} style={{ display: "flex", alignItems: "center", gap: 10 }}>
                    <span style={{ minWidth: 80, color: "var(--text-2)", fontSize: 12 }}>{word}</span>
                    <div style={{ flex: 1, height: 4, background: "var(--border)", borderRadius: 2, overflow: "hidden" }}>
                      <div style={{ width: barWidth, height: "100%", background: color, borderRadius: 2, transition: "width 0.6s ease" }} />
                    </div>
                    <span style={{ minWidth: 36, color, fontSize: 12, fontVariantNumeric: "tabular-nums", textAlign: "right" }}>
                      {score.toFixed(2)}
                    </span>
                    <span style={{ color: "var(--text-3)", fontSize: 11, minWidth: 110 }}>← {note}</span>
                  </div>
                );
              })}
            </div>
            <p style={{ color: "var(--text-3)", fontSize: 11, marginTop: 12, lineHeight: 1.6 }}>
              No keywords needed — the AI understands that &quot;developer&quot; and &quot;engineer&quot; mean nearly the same thing,
              so profiles using either word will both appear in your results.
            </p>
          </div>
        </div>
      )}
    </div>
  );
}
