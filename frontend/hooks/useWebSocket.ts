"use client";

import { useEffect, useRef, useCallback } from "react";

export type WSEvent = {
  event: string;
  sessionId: string;
  data: Record<string, unknown>;
};

export function useWebSocket(
  url: string | null,
  onMessage: (evt: WSEvent) => void
) {
  const wsRef = useRef<WebSocket | null>(null);
  const onMessageRef = useRef(onMessage);
  onMessageRef.current = onMessage;

  useEffect(() => {
    if (!url) return;

    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onmessage = (e) => {
      try {
        const parsed = JSON.parse(e.data) as WSEvent;
        onMessageRef.current(parsed);
      } catch {
        // ignore malformed frames
      }
    };

    return () => {
      ws.close();
      wsRef.current = null;
    };
  }, [url]);

  const waitForOpen = useCallback((): Promise<void> => {
    return new Promise((resolve, reject) => {
      const ws = wsRef.current;
      if (!ws) return reject(new Error("no websocket"));
      if (ws.readyState === WebSocket.OPEN) return resolve();
      ws.addEventListener("open", () => resolve(), { once: true });
      ws.addEventListener("error", () => reject(new Error("ws error")), { once: true });
    });
  }, []);

  return { waitForOpen };
}
