"use client";

import { useEffect, useState } from "react";
import { useSSEQuery } from "@/lib/api";
import { incidents as incidentsAPI } from "@/lib/api";
import { QueryInput } from "@/components/QueryInterface/QueryInput";
import { StreamingResponse } from "@/components/QueryInterface/StreamingResponse";
import { SourcesPanel } from "@/components/QueryInterface/SourcesPanel";
import type { Incident } from "@/lib/types";

/**
 * Live incident query interface. Two-pane: composer left, streaming response
 * right. Sources render under the response once the stream completes.
 *
 * Query history is persisted to localStorage (last 20). Server-side history
 * needs a backend table; deferred to a later iteration.
 */
export default function QueryPage() {
  const sse = useSSEQuery();
  const [incidents, setIncidents] = useState<Incident[]>([]);
  const [hasSent, setHasSent] = useState(false);
  const [history, setHistory] = useState<string[]>([]);

  useEffect(() => {
    incidentsAPI
      .list()
      .then((r) => setIncidents((r.incidents ?? []).filter((i) => i.status !== "resolved")))
      .catch(() => {});
    try {
      const raw = localStorage.getItem("iq.queryHistory");
      if (raw) setHistory(JSON.parse(raw));
    } catch {
      // localStorage may be disabled
    }
  }, []);

  function handleSubmit(q: { query: string; incident_id?: string; doc_types?: string[] }) {
    setHasSent(true);
    setHistory((prev) => {
      const next = [q.query, ...prev.filter((p) => p !== q.query)].slice(0, 20);
      try {
        localStorage.setItem("iq.queryHistory", JSON.stringify(next));
      } catch {
        /* ignore */
      }
      return next;
    });
    sse.send(q);
  }

  return (
    <div className="grid h-[calc(100vh-4rem)] grid-cols-1 lg:grid-cols-[400px_1fr]">
      <QueryInput
        incidents={incidents}
        isStreaming={sse.isStreaming}
        history={history}
        onSubmit={handleSubmit}
        onAbort={sse.abort}
      />

      <div className="flex h-full min-h-0 flex-col">
        <StreamingResponse
          response={sse.response}
          isStreaming={sse.isStreaming}
          error={sse.error}
          hasSent={hasSent}
        />
        {sse.sources.length > 0 && !sse.isStreaming && <SourcesPanel sources={sse.sources} />}
      </div>
    </div>
  );
}
