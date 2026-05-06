"use client";

import { useState } from "react";
import { ChevronDown, ChevronRight, FileText } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import type { ChunkSource } from "@/lib/types";

interface Props {
  sources: ChunkSource[];
}

/**
 * Sources panel below the streaming response. Each card is collapsed by default
 * showing doc type + score + first ~120 chars; expand to see the full chunk.
 */
export function SourcesPanel({ sources }: Props) {
  const [open, setOpen] = useState<Set<string>>(new Set());
  if (sources.length === 0) return null;

  function toggle(id: string) {
    setOpen((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  return (
    <div className="border-t border-border/60 bg-card/30 p-4">
      <div className="mb-2 flex items-center gap-2 text-xs text-muted-foreground">
        <FileText className="h-3 w-3" />
        <span className="uppercase tracking-wide">Sources ({sources.length})</span>
      </div>
      <div className="grid gap-2">
        {sources.map((s, i) => {
          const isOpen = open.has(s.chunk_id);
          const preview = s.content.slice(0, 160).replace(/\s+/g, " ");
          return (
            <div
              key={s.chunk_id}
              className="rounded-md border border-border/60 bg-background/50"
            >
              <button
                type="button"
                onClick={() => toggle(s.chunk_id)}
                className="flex w-full items-start gap-2 p-3 text-left hover:bg-secondary/30"
              >
                {isOpen ? (
                  <ChevronDown className="mt-0.5 h-3 w-3 shrink-0 text-muted-foreground" />
                ) : (
                  <ChevronRight className="mt-0.5 h-3 w-3 shrink-0 text-muted-foreground" />
                )}
                <div className="min-w-0 flex-1">
                  <div className="mb-1 flex flex-wrap items-center gap-2">
                    <span className="text-xs font-medium">#{i + 1}</span>
                    <Badge variant="outline" className="text-[10px]">{s.doc_type}</Badge>
                    <span className="font-mono text-[10px] text-muted-foreground">
                      score {s.score.toFixed(3)}
                    </span>
                  </div>
                  <div
                    className={cn(
                      "text-xs text-muted-foreground",
                      isOpen ? "whitespace-pre-wrap" : "truncate"
                    )}
                  >
                    {isOpen ? s.content : preview + (s.content.length > 160 ? "…" : "")}
                  </div>
                </div>
              </button>
            </div>
          );
        })}
      </div>
    </div>
  );
}
