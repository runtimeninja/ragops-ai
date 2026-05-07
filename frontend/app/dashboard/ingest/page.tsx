"use client";

import { useEffect, useState } from "react";
import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { DocumentUploader } from "@/components/DocumentUploader/Uploader";
import { documents as documentsAPI } from "@/lib/api";
import { relativeTime } from "@/lib/utils";
import type { Document } from "@/lib/types";

export default function IngestPage() {
  const [docs, setDocs] = useState<Document[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function refresh() {
    try {
      const r = await documentsAPI.list();
      setDocs(r.documents ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }
  useEffect(() => {
    refresh();
  }, []);

  async function del(id: string, title: string) {
    if (!confirm(`Delete "${title}" and all its chunks?`)) return;
    await documentsAPI.delete(id);
    refresh();
  }

  return (
    <div className="container max-w-5xl py-8">
      <div className="mb-8">
        <h1 className="text-2xl font-bold tracking-tight">Documents</h1>
        <p className="text-sm text-muted-foreground">
          Ingest runbooks, postmortems, Slack exports, and other knowledge sources.
          Chunked and embedded automatically.
        </p>
      </div>

      <div className="grid gap-6 lg:grid-cols-[1fr_1fr]">
        <Card>
          <CardHeader>
            <CardTitle>Add document</CardTitle>
          </CardHeader>
          <CardContent>
            <DocumentUploader onIndexed={refresh} />
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle>Indexed documents</CardTitle>
            <Button variant="ghost" size="sm" onClick={refresh}>Refresh</Button>
          </CardHeader>
          <CardContent>
            {error && (
              <div className="mb-3 rounded-md border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive">
                {error}
              </div>
            )}
            {!docs && (
              <div className="space-y-2">
                <Skeleton className="h-12 w-full" />
                <Skeleton className="h-12 w-full" />
                <Skeleton className="h-12 w-full" />
              </div>
            )}
            {docs && docs.length === 0 && (
              <div className="rounded-md border border-border/60 p-6 text-center text-sm text-muted-foreground">
                No documents yet — add one on the left.
              </div>
            )}
            {docs && docs.length > 0 && (
              <div className="divide-y divide-border/60">
                {docs.map((d) => (
                  <div key={d.id} className="flex items-center justify-between gap-3 py-3">
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-sm font-medium">{d.title}</div>
                      <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                        <Badge variant="outline">{d.source_type}</Badge>
                        <span>added {relativeTime(d.created_at)}</span>
                      </div>
                    </div>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => del(d.id, d.title)}
                      aria-label={`Delete ${d.title}`}
                    >
                      <Trash2 className="h-4 w-4 text-muted-foreground" />
                    </Button>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
