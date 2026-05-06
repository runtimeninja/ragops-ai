"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { FileSearch, FileText, Loader2 } from "lucide-react";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { Timeline } from "@/components/IncidentTimeline/Timeline";
import { incidents as incidentsAPI } from "@/lib/api";
import { formatTime } from "@/lib/utils";
import type { Incident, IncidentEvent } from "@/lib/types";

/**
 * Incident detail. Polls every 5s for fresh timeline if the incident is
 * still firing; stops polling on resolved.
 */
export default function IncidentDetailPage() {
  const params = useParams();
  const id = String(params.id);

  const [data, setData] = useState<{ incident: Incident; timeline: IncidentEvent[] } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pmLoading, setPmLoading] = useState(false);
  const [pmStatus, setPmStatus] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    let timer: ReturnType<typeof setInterval> | null = null;

    async function fetchOnce() {
      try {
        const d = await incidentsAPI.get(id);
        if (cancelled) return;
        setData(d);
        if (d.incident.status !== "firing" && timer) {
          clearInterval(timer);
          timer = null;
        }
      } catch (e) {
        if (!cancelled) setError(e instanceof Error ? e.message : String(e));
      }
    }

    fetchOnce();
    timer = setInterval(fetchOnce, 5000);
    return () => {
      cancelled = true;
      if (timer) clearInterval(timer);
    };
  }, [id]);

  async function triggerPostmortem() {
    setPmLoading(true);
    setPmStatus(null);
    try {
      const r = await incidentsAPI.triggerPostmortem(id);
      setPmStatus(r.status === "queued" ? "Postmortem draft created — generation will run asynchronously." : "Postmortem created.");
    } catch (e) {
      setPmStatus(e instanceof Error ? e.message : String(e));
    } finally {
      setPmLoading(false);
    }
  }

  if (error) {
    return (
      <div className="container max-w-5xl py-8">
        <div className="rounded-md border border-destructive/40 bg-destructive/10 p-4 text-sm text-destructive">
          {error}
        </div>
      </div>
    );
  }
  if (!data) {
    return (
      <div className="container max-w-5xl space-y-4 py-8">
        <Skeleton className="h-8 w-1/2" />
        <Skeleton className="h-32 w-full" />
      </div>
    );
  }

  const { incident, timeline } = data;
  const isLive = incident.status === "firing";

  return (
    <div className="container max-w-5xl py-8">
      <div className="mb-6">
        <div className="mb-2 flex flex-wrap items-center gap-2">
          <Badge variant="outline" className={`sev-${incident.severity}`}>{incident.severity}</Badge>
          <Badge variant="outline" className={`status-${incident.status}`}>{incident.status}</Badge>
          {incident.external_id && (
            <Badge variant="outline" className="font-mono">{incident.external_id}</Badge>
          )}
        </div>
        <h1 className="text-2xl font-bold tracking-tight">{incident.title}</h1>
        <div className="mt-2 text-xs text-muted-foreground">
          Started {formatTime(incident.started_at)}
          {incident.resolved_at && <> · Resolved {formatTime(incident.resolved_at)}</>}
          {incident.affected_services.length > 0 && (
            <> · Services: {incident.affected_services.join(", ")}</>
          )}
        </div>
      </div>

      <div className="mb-6 flex flex-wrap gap-2">
        <Button asChild variant="outline">
          <Link href={`/dashboard/query?incident_id=${incident.id}`}>
            <FileSearch className="mr-2 h-4 w-4" /> Query with this incident
          </Link>
        </Button>
        <Button onClick={triggerPostmortem} disabled={pmLoading}>
          {pmLoading ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : <FileText className="mr-2 h-4 w-4" />}
          {incident.status === "resolved" ? "Generate postmortem" : "Draft postmortem"}
        </Button>
        <Button asChild variant="ghost">
          <Link href={`/dashboard/postmortems/${incident.id}`}>View postmortem</Link>
        </Button>
      </div>

      {pmStatus && (
        <div className="mb-4 rounded-md border border-emerald-500/40 bg-emerald-500/10 p-3 text-sm text-emerald-300">
          {pmStatus}
        </div>
      )}

      <Card>
        <CardHeader>
          <CardTitle>Timeline</CardTitle>
          <CardDescription>
            {isLive ? "Live — refreshing every 5 seconds" : "Final timeline"}
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Timeline events={timeline} liveDot={isLive} />
        </CardContent>
      </Card>
    </div>
  );
}
