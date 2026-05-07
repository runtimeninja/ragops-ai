"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Activity, FileSearch, FileText, Upload } from "lucide-react";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { incidents as incidentsAPI, documents as documentsAPI } from "@/lib/api";
import { relativeTime } from "@/lib/utils";
import type { Document, Incident } from "@/lib/types";

export default function OverviewPage() {
  const [stats, setStats] = useState<{ docs: Document[]; incs: Incident[] } | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([documentsAPI.list(), incidentsAPI.list()])
      .then(([d, i]) =>
        setStats({ docs: d.documents ?? [], incs: i.incidents ?? [] })
      )
      .catch((e) => setError(e instanceof Error ? e.message : String(e)));
  }, []);

  return (
    <div className="container max-w-6xl py-8">
      <div className="mb-8">
        <h1 className="text-2xl font-bold tracking-tight">Overview</h1>
        <p className="text-sm text-muted-foreground">Recent activity across your tenant</p>
      </div>

      {error && (
        <div className="mb-6 rounded-md border border-destructive/40 bg-destructive/10 p-4 text-sm text-destructive">
          Couldn&apos;t load dashboard data: {error}
        </div>
      )}

      <div className="mb-8 grid gap-4 md:grid-cols-4">
        <StatCard label="Documents" value={stats?.docs.length} icon={<Upload className="h-4 w-4" />} loading={!stats} />
        <StatCard label="Incidents" value={stats?.incs.length} icon={<Activity className="h-4 w-4" />} loading={!stats} />
        <StatCard label="Active firing" value={stats?.incs.filter((i) => i.status === "firing").length} icon={<Activity className="h-4 w-4" />} loading={!stats} />
        <StatCard label="Resolved (all-time)" value={stats?.incs.filter((i) => i.status === "resolved").length} icon={<FileText className="h-4 w-4" />} loading={!stats} />
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Recent incidents</CardTitle>
            <CardDescription>Latest 5 incidents</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            {!stats && <Skeleton className="h-20 w-full" />}
            {stats?.incs.slice(0, 5).map((i) => (
              <Link
                key={i.id}
                href={`/dashboard/incidents/${i.id}`}
                className="flex items-center justify-between rounded-md border border-border/60 p-3 hover:bg-secondary/50"
              >
                <div className="min-w-0">
                  <div className="truncate text-sm font-medium">{i.title}</div>
                  <div className="text-xs text-muted-foreground">{relativeTime(i.started_at)}</div>
                </div>
                <Badge variant="outline" className={`status-${i.status}`}>{i.status}</Badge>
              </Link>
            ))}
            {stats?.incs.length === 0 && (
              <div className="text-sm text-muted-foreground">No incidents yet.</div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Quick actions</CardTitle>
            <CardDescription>Jump straight to what you need</CardDescription>
          </CardHeader>
          <CardContent className="grid gap-2">
            <QuickAction href="/dashboard/query" icon={<FileSearch className="h-4 w-4" />} label="Query the knowledge base" />
            <QuickAction href="/dashboard/ingest" icon={<Upload className="h-4 w-4" />} label="Ingest a runbook or postmortem" />
            <QuickAction href="/dashboard/incidents" icon={<Activity className="h-4 w-4" />} label="See all incidents" />
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

function StatCard({
  label, value, icon, loading,
}: { label: string; value?: number; icon: React.ReactNode; loading?: boolean }) {
  return (
    <Card>
      <CardContent className="pt-6">
        <div className="mb-2 flex items-center gap-2 text-xs text-muted-foreground">
          {icon}
          <span>{label}</span>
        </div>
        {loading ? <Skeleton className="h-8 w-16" /> : <div className="text-2xl font-semibold">{value ?? 0}</div>}
      </CardContent>
    </Card>
  );
}

function QuickAction({ href, icon, label }: { href: string; icon: React.ReactNode; label: string }) {
  return (
    <Link
      href={href}
      className="flex items-center gap-3 rounded-md border border-border/60 p-3 text-sm hover:bg-secondary/50"
    >
      <span className="flex h-8 w-8 items-center justify-center rounded-md bg-primary/10 text-primary">{icon}</span>
      <span>{label}</span>
    </Link>
  );
}
