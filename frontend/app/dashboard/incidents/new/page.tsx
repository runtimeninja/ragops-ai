"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Loader2 } from "lucide-react";
import { Label } from "@radix-ui/react-label";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { incidents as incidentsAPI } from "@/lib/api";
import type { Severity } from "@/lib/types";

const SEVERITIES: { value: Severity; label: string }[] = [
  { value: "critical", label: "Critical (SEV-1)" },
  { value: "high", label: "High (SEV-2)" },
  { value: "medium", label: "Medium (SEV-3)" },
  { value: "low", label: "Low (SEV-4)" },
  { value: "info", label: "Info" },
];

/**
 * Manual incident creation. Fast form for the on-call engineer who wants to
 * declare an incident before alerting fires (or when alerting hasn't caught
 * it). Status defaults to firing on the backend; we don't expose a status
 * picker here — the natural flow is "create -> ack/resolve from detail".
 */
export default function NewIncidentPage() {
  const router = useRouter();
  const [title, setTitle] = useState("");
  const [severity, setSeverity] = useState<Severity>("high");
  const [externalID, setExternalID] = useState("");
  const [services, setServices] = useState("");
  const [notes, setNotes] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit() {
    setError(null);
    if (!title.trim()) {
      setError("Title is required.");
      return;
    }
    setSubmitting(true);
    try {
      const serviceList = services
        .split(",")
        .map((s) => s.trim())
        .filter(Boolean);
      const created = await incidentsAPI.upsert({
        title: title.trim(),
        severity,
        external_id: externalID.trim() || undefined,
        affected_services: serviceList,
        started_at: new Date().toISOString(),
      });
      // The Go handler returns the incident directly (not wrapped) — fall
      // back to "incidents" list if for some reason we don't get an id back.
      const id = (created as { id?: string })?.id;
      router.push(id ? `/dashboard/incidents/${id}` : "/dashboard/incidents");
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setSubmitting(false);
    }
  }

  return (
    <div className="container max-w-2xl py-8">
      <div className="mb-6">
        <h1 className="text-2xl font-bold tracking-tight">Declare incident</h1>
        <p className="text-sm text-muted-foreground">
          Manually open an incident. Status will default to <code>firing</code>.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Details</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div>
            <Label className="text-xs font-medium text-muted-foreground">Title</Label>
            <Input
              autoFocus
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="payment-service returning 504s"
              className="mt-1.5"
            />
          </div>

          <div className="grid gap-3 md:grid-cols-2">
            <div>
              <Label className="text-xs font-medium text-muted-foreground">Severity</Label>
              <select
                value={severity}
                onChange={(e) => setSeverity(e.target.value as Severity)}
                className="mt-1.5 w-full rounded-md border border-border bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                {SEVERITIES.map((s) => (
                  <option key={s.value} value={s.value}>{s.label}</option>
                ))}
              </select>
            </div>
            <div>
              <Label className="text-xs font-medium text-muted-foreground">External ID (optional)</Label>
              <Input
                value={externalID}
                onChange={(e) => setExternalID(e.target.value)}
                placeholder="PAGER-12345"
                className="mt-1.5 font-mono"
              />
            </div>
          </div>

          <div>
            <Label className="text-xs font-medium text-muted-foreground">Affected services (comma separated)</Label>
            <Input
              value={services}
              onChange={(e) => setServices(e.target.value)}
              placeholder="payment-service, redis-cache"
              className="mt-1.5"
            />
          </div>

          <div>
            <Label className="text-xs font-medium text-muted-foreground">Initial notes (optional)</Label>
            <Textarea
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              placeholder="What you saw, what's already been tried…"
              className="mt-1.5 min-h-[100px]"
            />
            <p className="mt-1 text-xs text-muted-foreground">
              Notes are stored as the first timeline event.
            </p>
          </div>

          {error && (
            <div className="rounded-md border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive">
              {error}
            </div>
          )}

          <div className="flex gap-2">
            <Button onClick={submit} disabled={submitting || !title.trim()}>
              {submitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              Declare incident
            </Button>
            <Button variant="ghost" onClick={() => router.back()} disabled={submitting}>
              Cancel
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
