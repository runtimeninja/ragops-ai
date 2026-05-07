"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { incidents as incidentsAPI } from "@/lib/api";
import { relativeTime } from "@/lib/utils";
import type { Incident } from "@/lib/types";

/**
 * Postmortems index. We don't yet have a /v1/postmortems list endpoint, so
 * we list incidents and let the user click in to see the corresponding
 * postmortem. Once /v1/postmortems lands we'll switch the data source.
 */
export default function PostmortemsListPage() {
  const [list, setList] = useState<Incident[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    incidentsAPI
      .list()
      .then((r) => setList(r.incidents ?? []))
      .catch((e) => setError(e instanceof Error ? e.message : String(e)));
  }, []);

  return (
    <div className="container max-w-5xl py-8">
      <div className="mb-6">
        <h1 className="text-2xl font-bold tracking-tight">Postmortems</h1>
        <p className="text-sm text-muted-foreground">
          One postmortem per incident. Drafts are auto-generated on resolve.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Incidents with postmortems</CardTitle>
        </CardHeader>
        <CardContent>
          {error && (
            <div className="mb-3 rounded-md border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive">
              {error}
            </div>
          )}
          {!list && (
            <div className="space-y-2">
              <Skeleton className="h-12 w-full" />
              <Skeleton className="h-12 w-full" />
            </div>
          )}
          {list && list.length === 0 && (
            <div className="rounded-md border border-border/60 p-6 text-center text-sm text-muted-foreground">
              No incidents yet.
            </div>
          )}
          {list && list.length > 0 && (
            <div className="divide-y divide-border/60">
              {list.map((i) => (
                <Link
                  key={i.id}
                  href={`/dashboard/postmortems/${i.id}`}
                  className="flex items-center justify-between gap-4 py-3 hover:bg-secondary/30"
                >
                  <div className="min-w-0">
                    <div className="truncate text-sm font-medium">{i.title}</div>
                    <div className="text-xs text-muted-foreground">{relativeTime(i.started_at)}</div>
                  </div>
                  <div className="flex items-center gap-2">
                    <Badge variant="outline" className={`status-${i.status}`}>{i.status}</Badge>
                  </div>
                </Link>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
