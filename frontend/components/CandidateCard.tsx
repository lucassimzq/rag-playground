"use client";

export type Candidate = {
  profileId: string;
  name: string;
  role: string;
  industry: string;
  yearsExp: number;
  similarity: number;
  bioPreview: string;
  previewVector?: number[];
};

export function CandidateCard({ candidate, index }: { candidate: Candidate; index: number }) {
  const pct = Math.round(candidate.similarity * 1000) / 10;

  return (
    <div
      className="fade-up"
      style={{
        padding: "12px 14px",
        borderLeft: `2px solid ${pct >= 85 ? "var(--accent)" : "var(--border)"}`,
        background: "var(--bg-card)",
        animationDelay: `${index * 60}ms`,
        animationFillMode: "both",
      }}
    >
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", gap: 12, flexWrap: "wrap" }}>
        <div style={{ display: "flex", gap: 8, alignItems: "baseline", flexWrap: "wrap" }}>
          <span style={{ color: "var(--text-1)", fontWeight: 500 }}>{candidate.name}</span>
          <span style={{ color: "var(--text-3)" }}>·</span>
          <span style={{ color: "var(--text-2)", fontSize: 12 }}>{candidate.role}</span>
          <span style={{ color: "var(--text-3)" }}>·</span>
          <span style={{ color: "var(--text-3)", fontSize: 12 }}>{candidate.industry}</span>
          <span style={{ color: "var(--text-3)" }}>·</span>
          <span style={{ color: "var(--text-3)", fontSize: 12 }}>{candidate.yearsExp}y</span>
        </div>
        <span
          style={{
            fontSize: 12,
            color: pct >= 85 ? "var(--accent)" : pct >= 70 ? "var(--amber)" : "var(--text-3)",
            fontWeight: 500,
            flexShrink: 0,
          }}
        >
          {pct.toFixed(1)}% match
        </span>
      </div>

      <div className="sim-bar-track" style={{ marginTop: 8, marginBottom: 8 }}>
        <div className="sim-bar-fill" style={{ width: `${pct}%` }} />
      </div>

      <p style={{ fontSize: 12, color: "var(--text-3)", margin: 0, lineHeight: 1.5 }}>
        {candidate.bioPreview}
      </p>
    </div>
  );
}
