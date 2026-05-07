"use client";

/**
 * Typed client for the IncidentIQ backend, talking through the Next.js proxy
 * route at /api/proxy/* so the access token stays server-side.
 *
 * For the streaming /query endpoint we expose a custom hook because EventSource
 * doesn't support POST bodies — we use fetch + ReadableStream instead.
 */

import { useCallback, useRef, useState } from "react";
import type {
  ChunkSource,
  Document,
  Incident,
  IncidentEvent,
  Postmortem,
  StreamEvent,
} from "./types";

const BASE = "/api/proxy";

class APIError extends Error {
  constructor(public status: number, message: string) {
    super(message);
    this.name = "APIError";
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init.headers ?? {}),
    },
  });
  if (!res.ok) {
    const body = await res.text();
    throw new APIError(res.status, body || `HTTP ${res.status}`);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

// ── Documents ────────────────────────────────────────────────────────────
export const documents = {
  list: () => request<{ documents: Document[] }>(`/v1/documents`),
  create: (body: {
    title: string;
    source_type: string;
    source_url?: string;
    content: string;
    service_tags?: string[];
  }) =>
    request<{ document: Document; status: string; message: string }>(
      `/v1/documents`,
      { method: "POST", body: JSON.stringify(body) }
    ),
  delete: (id: string) =>
    request<void>(`/v1/documents/${id}`, { method: "DELETE" }),
};

// ── Incidents ────────────────────────────────────────────────────────────
export const incidents = {
  list: () => request<{ incidents: Incident[] }>(`/v1/incidents`),
  upsert: (body: Partial<Incident> & Pick<Incident, "title" | "severity">) =>
    request<Incident>(`/v1/incidents`, {
      method: "POST",
      body: JSON.stringify(body),
    }),
  get: (id: string) =>
    request<{ incident: Incident; timeline: IncidentEvent[] }>(
      `/v1/incidents/${id}`
    ),
  triggerPostmortem: (id: string) =>
    request<{ postmortem: Postmortem; status: string }>(
      `/v1/incidents/${id}/postmortem`,
      { method: "POST" }
    ),
  getPostmortem: (id: string) =>
    request<Postmortem>(`/v1/incidents/${id}/postmortem`),
};

// ── Postmortems ──────────────────────────────────────────────────────────
export const postmortems = {
  update: (id: string, content: unknown, status: "draft" | "published" = "draft") =>
    request<Postmortem>(`/v1/postmortems/${id}`, {
      method: "PUT",
      body: JSON.stringify({ content, status }),
    }),
  publish: (id: string) =>
    request<Postmortem>(`/v1/postmortems/${id}/publish`, { method: "POST" }),
};

// ── Streaming query ──────────────────────────────────────────────────────
export interface QueryOptions {
  query: string;
  incident_id?: string;
  doc_types?: string[];
  limit?: number;
}

export interface UseSSEQueryReturn {
  response: string;
  sources: ChunkSource[];
  isStreaming: boolean;
  error: string | null;
  send: (opts: QueryOptions) => Promise<void>;
  abort: () => void;
  reset: () => void;
}

/**
 * useSSEQuery: streams /api/v1/query over the proxy.
 *
 * Why a custom hook (and not EventSource): EventSource only supports GET and
 * doesn't allow setting headers or a body. The /query endpoint takes a JSON
 * body and Authorization, so we drop down to fetch + ReadableStream + manual
 * SSE parsing. Our backend emits the same `data: {json}\n\n` framing that
 * EventSource uses, so the protocol is compatible — only the client differs.
 */
export function useSSEQuery(): UseSSEQueryReturn {
  const [response, setResponse] = useState("");
  const [sources, setSources] = useState<ChunkSource[]>([]);
  const [isStreaming, setIsStreaming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const abortRef = useRef<AbortController | null>(null);

  const reset = useCallback(() => {
    setResponse("");
    setSources([]);
    setError(null);
  }, []);

  const abort = useCallback(() => {
    abortRef.current?.abort();
    setIsStreaming(false);
  }, []);

  const send = useCallback(async (opts: QueryOptions) => {
    abortRef.current?.abort();
    const controller = new AbortController();
    abortRef.current = controller;

    setResponse("");
    setSources([]);
    setError(null);
    setIsStreaming(true);

    try {
      const res = await fetch(`${BASE}/v1/query`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Accept: "text/event-stream",
        },
        body: JSON.stringify(opts),
        signal: controller.signal,
      });
      if (!res.ok || !res.body) {
        const text = await res.text().catch(() => "");
        throw new Error(text || `HTTP ${res.status}`);
      }

      const reader = res.body.getReader();
      const decoder = new TextDecoder();
      let buffer = "";

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });

        // SSE framing: events are separated by a blank line ("\n\n").
        let sep = buffer.indexOf("\n\n");
        while (sep !== -1) {
          const raw = buffer.slice(0, sep);
          buffer = buffer.slice(sep + 2);
          const dataLine = raw
            .split("\n")
            .find((l) => l.startsWith("data: "));
          if (dataLine) {
            const payload = dataLine.slice(6).trim();
            if (payload === "[DONE]") break;
            try {
              const event = JSON.parse(payload) as StreamEvent;
              if (event.type === "token") {
                setResponse((prev) => prev + event.content);
              } else if (event.type === "done") {
                setSources(event.sources ?? []);
              } else if (event.type === "error") {
                setError(event.message);
              }
            } catch {
              // Tolerate malformed events — log to console for debugging
              // without breaking the stream.
              console.warn("malformed SSE payload", payload);
            }
          }
          sep = buffer.indexOf("\n\n");
        }
      }
    } catch (e) {
      if (e instanceof Error && e.name !== "AbortError") {
        setError(e.message);
      }
    } finally {
      setIsStreaming(false);
    }
  }, []);

  return { response, sources, isStreaming, error, send, abort, reset };
}
