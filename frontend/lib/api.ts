const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:4000";
const WS_URL = process.env.NEXT_PUBLIC_WS_URL ?? "ws://localhost:4000";

export async function submitQuery(sessionId: string, query: string): Promise<void> {
  const res = await fetch(`${API_URL}/query`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ sessionId, query }),
  });
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(`query failed ${res.status}: ${text}`);
  }
}

export function getWsUrl(sessionId: string): string {
  return `${WS_URL}/ws?sessionId=${encodeURIComponent(sessionId)}`;
}
