"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { AlertTriangle, ArrowRight } from "lucide-react";
import { incidents as incidentsAPI } from "@/lib/api";
import type { Incident } from "@/lib/types";

/**
 * IncidentBanner: shown at the top of every dashboard page when one or more
 * incidents are in the firing state. Polls every 30s — cheap enough at
 * tenant scale and good enough for an ops tool (real-time pub/sub deferred
 * to a later iteration when we add WebSockets).
 */
export function IncidentBanner() {
  const [firing, setFiring] = useState<Incident[]>([]);

  useEffect(() => {
    let cancelled = false;
    async function tick() {
      try {
        const { incidents: list } = await incidentsAPI.list();
        if (cancelled) return;
        setFiring(list.filter((i) => i.status === "firing"));
      } catch {
        // Silent — banner is non-critical, don't surface noise.
      }
    }
    tick();
    const t = window.setInterval(tick, 30_000);
    return () => {
      cancelled = true;
      window.clearInterval(t);
    };
  }, []);

  if (firing.length === 0) return null;

  const top = firing[0];
  return (
    <div className="border-b border-red-500/30 bg-red-500/10 px-6 py-2 text-sm">
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-2 text-red-300">
          <AlertTriangle className="h-4 w-4 shrink-0 animate-pulse-glow" />
          <span className="font-medium">
            {firing.length === 1
              ? `Active incident: ${top.title}`
              : `${firing.length} active incidents — ${top.title}`}
          </span>
          <span className="text-xs text-red-300/80">({top.severity})</span>
        </div>
        <Link
          href={`/dashboard/incidents/${top.id}`}
          className="flex items-center gap-1 text-xs text-red-200 hover:text-red-100"
        >
          View <ArrowRight className="h-3 w-3" />
        </Link>
      </div>
    </div>
  );
}
