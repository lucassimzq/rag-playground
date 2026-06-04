"use client";

import { ReactNode } from "react";

export type StageState = "idle" | "active" | "complete" | "error";

type Props = {
  index: number;
  label: string;
  state: StageState;
  summary?: string;
  errorMsg?: string;
  children?: ReactNode;
};

function StatusBadge({ state, summary, errorMsg }: { state: StageState; summary?: string; errorMsg?: string }) {
  if (state === "idle") {
    return <span style={{ color: "var(--text-3)", fontSize: 12 }}>○ waiting</span>;
  }
  if (state === "active") {
    return (
      <span className="pulse-amber" style={{ color: "var(--amber)", fontSize: 12 }}>
        ⟳ running...
      </span>
    );
  }
  if (state === "complete") {
    return (
      <span style={{ color: "var(--accent)", fontSize: 12 }}>
        ✓ {summary}
      </span>
    );
  }
  return (
    <span style={{ color: "var(--red)", fontSize: 12 }}>
      ✗ {errorMsg ?? "error"}
    </span>
  );
}

export function PipelineStage({ index, label, state, summary, errorMsg, children }: Props) {
  const isLit = state !== "idle";

  return (
    <div
      style={{
        paddingLeft: 16,
        borderLeft: `2px solid ${
          state === "complete" ? "var(--accent)"
          : state === "active" ? "var(--amber)"
          : state === "error" ? "var(--red)"
          : "var(--border)"
        }`,
        transition: "border-color 0.3s ease",
        opacity: isLit ? 1 : 0.45,
      }}
    >
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 16 }}>
        <div style={{ display: "flex", gap: 12, alignItems: "center" }}>
          <span style={{ color: "var(--text-3)", fontSize: 12, minWidth: 16 }}>
            {index}
          </span>
          <span style={{ color: isLit ? "var(--text-1)" : "var(--text-3)", fontSize: 13, fontWeight: 500 }}>
            {label}
          </span>
        </div>
        <StatusBadge state={state} summary={summary} errorMsg={errorMsg} />
      </div>

      {state === "complete" && children && (
        <div className="fade-up" style={{ marginTop: 10, paddingLeft: 28 }}>
          {children}
        </div>
      )}

      {state === "active" && children && (
        <div style={{ marginTop: 10, paddingLeft: 28 }}>
          {children}
        </div>
      )}
    </div>
  );
}
