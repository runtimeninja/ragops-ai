"use client";

import { Activity, AlertCircle, CheckCircle2, FileText } from "lucide-react";
import type { IncidentEvent } from "@/lib/types";
import { formatTime } from "@/lib/utils";

interface Props {
  events: IncidentEvent[];
  liveDot?: boolean;
}

const ICONS: Record<string, React.ReactNode> = {
  alert: <AlertCircle className="h-3 w-3" />,
  resolved: <CheckCircle2 className="h-3 w-3" />,
  note: <FileText className="h-3 w-3" />,
};

export function Timeline({ events, liveDot }: Props) {
  if (events.length === 0) {
    return (
      <div className="rounded-md border border-border/60 p-6 text-center text-sm text-muted-foreground">
        No events yet.
      </div>
    );
  }

  return (
    <ol className="relative space-y-6 border-l border-border/60 pl-6">
      {events.map((e, i) => (
        <li key={e.id} className="relative">
          <span
            className={`absolute -left-[33px] flex h-6 w-6 items-center justify-center rounded-full bg-card ring-2 ring-border ${
              i === 0 && liveDot ? "animate-pulse-glow ring-primary" : ""
            }`}
          >
            {ICONS[e.event_type] ?? <Activity className="h-3 w-3" />}
          </span>
          <div className="text-xs text-muted-foreground">
            {formatTime(e.occurred_at)} · <span className="font-mono">{e.event_type}</span>
          </div>
          <div className="mt-1 text-sm">{e.content}</div>
        </li>
      ))}
    </ol>
  );
}
