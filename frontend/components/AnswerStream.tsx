"use client";

import ReactMarkdown from "react-markdown";

export function AnswerStream({ text, streaming }: { text: string; streaming: boolean }) {
  if (!text && !streaming) return null;

  return (
    <div
      className="fade-up"
      style={{
        marginTop: 12,
        padding: "14px 16px",
        background: "var(--bg-card)",
        border: "1px solid var(--border)",
        borderRadius: 4,
      }}
    >
      <div style={{ fontSize: 12, color: "var(--text-3)", marginBottom: 10, letterSpacing: "0.04em" }}>
        <span style={{ color: "var(--accent)" }}>✓</span> gemini response
      </div>

      {streaming ? (
        <p style={{ margin: 0, fontSize: 13, color: "var(--text-2)", lineHeight: 1.8, whiteSpace: "pre-wrap" }}>
          {text}
          <span className="cursor-blink">▌</span>
        </p>
      ) : (
        <div className="markdown-body">
          <ReactMarkdown>{text}</ReactMarkdown>
        </div>
      )}
    </div>
  );
}
