"use client";

import { useEffect, useRef, useState } from "react";
import { Sparkles, StopCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Badge } from "@/components/ui/badge";
import { Label } from "@radix-ui/react-label";
import type { Incident } from "@/lib/types";

const DOC_TYPES: { value: string; label: string }[] = [
  { value: "runbook", label: "Runbooks" },
  { value: "postmortem", label: "Postmortems" },
  { value: "logs", label: "Logs" },
  { value: "github", label: "Deploys" },
];

interface Props {
  incidents: Incident[];
  isStreaming: boolean;
  history?: string[];
  onSubmit: (q: { query: string; incident_id?: string; doc_types?: string[] }) => void;
  onAbort: () => void;
}

/**
 * Composer panel for the query page. Cmd/Ctrl+Enter submits; the textarea
 * grows to ~10 lines before scrolling. Doc-type filter is a chip toggle row;
 * incident selector pulls from currently-firing + recently-resolved incidents.
 */
export function QueryInput({ incidents, isStreaming, history, onSubmit, onAbort }: Props) {
  const [query, setQuery] = useState("");
  const [incidentId, setIncidentId] = useState<string>("");
  const [docTypes, setDocTypes] = useState<string[]>([]);
  const taRef = useRef<HTMLTextAreaElement>(null);

  // Cmd/Ctrl+Enter to submit
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === "Enter") {
        if (taRef.current === document.activeElement && query.trim() && !isStreaming) {
          submit();
        }
      }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [query, isStreaming, incidentId, docTypes]);

  function submit() {
    if (!query.trim() || isStreaming) return;
    onSubmit({
      query: query.trim(),
      incident_id: incidentId || undefined,
      doc_types: docTypes.length > 0 ? docTypes : undefined,
    });
  }

  function toggleDocType(v: string) {
    setDocTypes((prev) => (prev.includes(v) ? prev.filter((x) => x !== v) : [...prev, v]));
  }

  return (
    <div className="flex h-full flex-col gap-4 border-r border-border/60 bg-card/30 p-6">
      <div>
        <Label className="text-xs font-medium text-muted-foreground">Question</Label>
        <Textarea
          ref={taRef}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Describe the incident or ask a question. e.g. 'payment-service is returning 504s — what does the runbook say?'"
          className="mt-2 min-h-[140px] resize-none font-mono"
          disabled={isStreaming}
        />
        <div className="mt-1 text-[10px] text-muted-foreground">
          ⌘/Ctrl + ↵ to submit
        </div>
      </div>

      <div>
        <Label className="text-xs font-medium text-muted-foreground">Incident (optional)</Label>
        <select
          value={incidentId}
          onChange={(e) => setIncidentId(e.target.value)}
          disabled={isStreaming}
          className="mt-2 w-full rounded-md border border-border bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <option value="">— None —</option>
          {incidents.map((i) => (
            <option key={i.id} value={i.id}>
              {i.title} ({i.severity}, {i.status})
            </option>
          ))}
        </select>
      </div>

      <div>
        <Label className="text-xs font-medium text-muted-foreground">Filter by source</Label>
        <div className="mt-2 flex flex-wrap gap-2">
          {DOC_TYPES.map((t) => {
            const active = docTypes.includes(t.value);
            return (
              <button
                key={t.value}
                type="button"
                onClick={() => toggleDocType(t.value)}
                disabled={isStreaming}
                className={`rounded-full px-3 py-1 text-xs ring-1 transition-colors ${
                  active
                    ? "bg-primary/15 text-primary ring-primary/40"
                    : "bg-secondary/30 text-muted-foreground ring-border hover:bg-secondary"
                }`}
              >
                {t.label}
              </button>
            );
          })}
        </div>
      </div>

      <div className="mt-auto flex gap-2">
        {isStreaming ? (
          <Button onClick={onAbort} variant="outline" className="flex-1">
            <StopCircle className="mr-2 h-4 w-4" /> Stop
          </Button>
        ) : (
          <Button onClick={submit} disabled={!query.trim()} className="flex-1">
            <Sparkles className="mr-2 h-4 w-4" /> Ask
          </Button>
        )}
      </div>

      {(incidentId || docTypes.length > 0) && (
        <div className="rounded-md border border-border/60 p-3 text-[10px] text-muted-foreground">
          <div className="mb-1 font-medium uppercase">Active filters</div>
          <div className="flex flex-wrap gap-1.5">
            {incidentId && <Badge variant="outline">incident</Badge>}
            {docTypes.map((d) => (
              <Badge key={d} variant="outline">{d}</Badge>
            ))}
          </div>
        </div>
      )}

      {history && history.length > 0 && (
        <div className="rounded-md border border-border/60 p-3">
          <div className="mb-1.5 text-[10px] font-medium uppercase text-muted-foreground">
            Recent
          </div>
          <div className="flex flex-col gap-1">
            {history.slice(0, 5).map((h, i) => (
              <button
                key={`${i}-${h}`}
                type="button"
                onClick={() => setQuery(h)}
                disabled={isStreaming}
                className="truncate rounded-sm px-1 py-0.5 text-left text-xs text-muted-foreground hover:bg-secondary/50 hover:text-foreground"
                title={h}
              >
                {h}
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
