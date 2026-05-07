"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { Plus } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Button } from "@/components/ui/button";
import { incidents as incidentsAPI } from "@/lib/api";
import { relativeTime } from "@/lib/utils";
import type { Incident, IncidentStatus } from "@/lib/types";

export default function IncidentsListPage() {
  const [list, setList] = useState<Incident[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [filter, setFilter] = useState<IncidentStatus | "all">("all");

  useEffect(() => {
    incidentsAPI
      .list()
      .then((r) => setList(r.incidents ?? []))
      .catch((e) => setError(e instanceof Error ? e.message : String(e)));
  }, []);

  const filtered = useMemo(() => {
    if (!list) return null;
    if (filter === "all") return list;
    return list.filter((i) => i.status === filter);
  }, [list, filter]);

  return (
    <div className="container max-w-6xl py-8">
      <div className="mb-6 flex items-end justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Incidents</h1>
          <p className="text-sm text-muted-foreground">
            All incidents tracked across this tenant.
          </p>
        </div>
        <Button asChild size="sm">
          <Link href="/dashboard/incidents/new"><Plus className="mr-2 h-4 w-4" /> New incident</Link>
        </Button>
      </div>

      <div className="mb-4 flex gap-2">
        {(["all", "firing", "acknowledged", "resolved"] as const).map((s) => (
          <button
            key={s}
            type="button"
            onClick={() => setFilter(s)}
            className={`rounded-full px-3 py-1 text-xs ring-1 transition-colors ${
              filter === s
                ? "bg-primary/15 text-primary ring-primary/40"
                : "bg-secondary/30 text-muted-foreground ring-border hover:bg-secondary"
            }`}
          >
            {s}
          </button>
        ))}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{filtered?.length ?? 0} incidents</CardTitle>
        </CardHeader>
        <CardContent>
          {error && (
            <div className="mb-3 rounded-md border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive">
              {error}
            </div>
          )}
          {!filtered && (
            <div className="space-y-2">
              <Skeleton className="h-12 w-full" />
              <Skeleton className="h-12 w-full" />
              <Skeleton className="h-12 w-full" />
            </div>
          )}
          {filtered && filtered.length === 0 && (
            <div className="rounded-md border border-border/60 p-6 text-center text-sm text-muted-foreground">
              No incidents in this view.
            </div>
          )}
          {filtered && filtered.length > 0 && (
            <div className="divide-y divide-border/60">
              {filtered.map((i) => {
                const duration = i.resolved_at
                  ? Math.round((+new Date(i.resolved_at) - +new Date(i.started_at)) / 60000)
                  : Math.round((Date.now() - +new Date(i.started_at)) / 60000);
                return (
                  <Link
                    key={i.id}
                    href={`/dashboard/incidents/${i.id}`}
                    className="grid grid-cols-[1fr_auto_auto_auto] items-center gap-4 py-3 hover:bg-secondary/30"
                  >
                    <div className="min-w-0">
                      <div className="truncate text-sm font-medium">{i.title}</div>
                      <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                        {i.affected_services.map((s) => (
                          <span key={s} className="font-mono">{s}</span>
                        ))}
                        {i.affected_services.length === 0 && <span>—</span>}
                      </div>
                    </div>
                    <Badge variant="outline" className={`sev-${i.severity}`}>{i.severity}</Badge>
                    <Badge variant="outline" className={`status-${i.status}`}>{i.status}</Badge>
                    <div className="w-20 text-right text-xs text-muted-foreground">
                      {duration}m · {relativeTime(i.started_at)}
                    </div>
                  </Link>
                );
              })}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
