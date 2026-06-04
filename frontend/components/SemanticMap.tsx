"use client";

import { Candidate } from "./CandidateCard";

type Props = {
  queryVector: number[];
  candidates: Candidate[];
};

function cellColor(queryVal: number, candidateVal: number): string {
  const diff = Math.abs(queryVal - candidateVal);
  if (diff < 0.03) return "var(--accent)";
  if (diff < 0.08) return "var(--amber)";
  return "var(--red)";
}

function fmt(n: number): string {
  return (n >= 0 ? " " : "") + n.toFixed(3);
}

export function SemanticMap({ queryVector, candidates }: Props) {
  const dims = queryVector.slice(0, 8);
  const dimLabels = dims.map((_, i) => `dim ${i + 1}`);

  return (
    <div>
      <p style={{ color: "var(--text-3)", fontSize: 11, letterSpacing: "0.04em", marginBottom: 12 }}>
        HOW THE COMPARISON WORKS — 8 OF 768 DIMENSIONS SHOWN
      </p>

      <div style={{ overflowX: "auto" }}>
        <table style={{ borderCollapse: "collapse", width: "100%", fontSize: 11, fontVariantNumeric: "tabular-nums" }}>
          <thead>
            <tr>
              <td style={{ paddingRight: 16, paddingBottom: 8, color: "var(--text-3)", minWidth: 110 }} />
              {dimLabels.map((label) => (
                <td key={label} style={{ paddingBottom: 8, paddingRight: 10, color: "var(--text-3)", textAlign: "right", whiteSpace: "nowrap" }}>
                  {label}
                </td>
              ))}
              <td style={{ paddingBottom: 8, paddingLeft: 16, color: "var(--text-3)", whiteSpace: "nowrap" }}>
                match
              </td>
            </tr>
          </thead>
          <tbody>
            {/* Query row */}
            <tr>
              <td style={{ paddingRight: 16, paddingBottom: 12, color: "var(--accent)", fontWeight: 500, whiteSpace: "nowrap" }}>
                → your query
              </td>
              {dims.map((v, i) => (
                <td key={i} style={{ paddingRight: 10, paddingBottom: 12, color: "var(--text-2)", textAlign: "right", whiteSpace: "nowrap" }}>
                  {fmt(v)}
                </td>
              ))}
              <td />
            </tr>

            {/* Divider */}
            <tr>
              <td colSpan={dims.length + 2} style={{ borderTop: "1px solid var(--border)", paddingBottom: 10 }} />
            </tr>

            {/* Candidate rows */}
            {candidates.map((c) => {
              const pct = Math.round(c.similarity * 1000) / 10;
              const cvec = (c.previewVector ?? []).slice(0, 8);
              return (
                <tr key={c.profileId}>
                  <td style={{ paddingRight: 16, paddingBottom: 10, color: "var(--text-2)", whiteSpace: "nowrap" }}>
                    {c.name}
                  </td>
                  {dims.map((qv, i) => {
                    const cv = cvec[i];
                    const color = cv !== undefined ? cellColor(qv, cv) : "var(--text-3)";
                    return (
                      <td key={i} style={{ paddingRight: 10, paddingBottom: 10, color, textAlign: "right", whiteSpace: "nowrap" }}>
                        {cv !== undefined ? fmt(cv) : "—"}
                      </td>
                    );
                  })}
                  <td style={{ paddingLeft: 16, paddingBottom: 10, whiteSpace: "nowrap", color: pct >= 85 ? "var(--accent)" : pct >= 70 ? "var(--amber)" : "var(--text-3)", fontWeight: 500 }}>
                    {pct.toFixed(1)}%
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      {/* Legend */}
      <div style={{ display: "flex", gap: 16, marginTop: 12, flexWrap: "wrap" }}>
        {[
          { color: "var(--accent)", label: "Close match (diff < 0.03)" },
          { color: "var(--amber)", label: "Near match (diff < 0.08)" },
          { color: "var(--red)",   label: "Different (diff ≥ 0.08)" },
        ].map(({ color, label }) => (
          <div key={label} style={{ display: "flex", alignItems: "center", gap: 6 }}>
            <div style={{ width: 8, height: 8, borderRadius: 2, background: color }} />
            <span style={{ fontSize: 11, color: "var(--text-3)" }}>{label}</span>
          </div>
        ))}
      </div>

      <p style={{ fontSize: 11, color: "var(--text-3)", marginTop: 10, lineHeight: 1.6 }}>
        The overall similarity score is computed across <strong style={{ color: "var(--text-2)" }}>all 768 dimensions</strong> at once using cosine similarity — not just these 8.
        Candidates whose number patterns most closely mirror your query&apos;s float to the top.
      </p>
    </div>
  );
}
