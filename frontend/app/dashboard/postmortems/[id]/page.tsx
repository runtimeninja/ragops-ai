"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { Skeleton } from "@/components/ui/skeleton";
import { PostmortemEditor } from "@/components/PostmortemEditor/Editor";
import { incidents as incidentsAPI } from "@/lib/api";
import type { Postmortem } from "@/lib/types";

/**
 * Postmortem detail/editor. Looks up by incident_id (one postmortem per incident).
 * If no postmortem exists yet, surfaces a helpful message instead of 404.
 */
export default function PostmortemDetailPage() {
  const params = useParams();
  const incidentId = String(params.id);

  const [pm, setPm] = useState<Postmortem | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    incidentsAPI
      .getPostmortem(incidentId)
      .then(setPm)
      .catch((e) => {
        const msg = e instanceof Error ? e.message : String(e);
        // 404 = no postmortem yet; everything else is an error.
        if (msg.includes("404") || msg.toLowerCase().includes("not found")) {
          setError("No postmortem yet. Trigger generation from the incident detail page.");
        } else {
          setError(msg);
        }
      })
      .finally(() => setLoading(false));
  }, [incidentId]);

  if (loading) {
    return (
      <div className="container max-w-4xl space-y-4 py-8">
        <Skeleton className="h-8 w-1/3" />
        <Skeleton className="h-32 w-full" />
        <Skeleton className="h-32 w-full" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="container max-w-4xl py-8">
        <div className="rounded-md border border-amber-500/40 bg-amber-500/10 p-4 text-sm text-amber-300">
          {error}
        </div>
      </div>
    );
  }

  return (
    <div className="container max-w-4xl py-8">
      <div className="mb-6">
        <h1 className="text-2xl font-bold tracking-tight">Postmortem</h1>
      </div>
      {pm && <PostmortemEditor postmortem={pm} />}
    </div>
  );
}
