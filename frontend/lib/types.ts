/**
 * TypeScript shapes mirroring the Go backend models. Kept hand-rolled (vs.
 * codegen) because the surface is small and codegen complexity isn't worth it
 * for a portfolio project.
 *
 * If a field is added to a Go struct, add it here too — the typecheck step
 * catches misalignments.
 */

export type UUID = string;

export interface Tenant {
  id: UUID;
  name: string;
  plan: "free" | "pro" | "enterprise";
  created_at: string;
}

export interface User {
  id: UUID;
  tenant_id: UUID;
  auth0_sub: string;
  email: string;
  role: "admin" | "member" | "viewer";
  created_at: string;
}

export type SourceType =
  | "runbook"
  | "postmortem"
  | "slack"
  | "github"
  | "upload"
  | "other";

export interface Document {
  id: UUID;
  tenant_id: UUID;
  title: string;
  source_type: SourceType;
  source_url?: string | null;
  content: string;
  metadata: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export type Severity = "critical" | "high" | "medium" | "low" | "info";
export type IncidentStatus = "firing" | "acknowledged" | "resolved";

export interface Incident {
  id: UUID;
  tenant_id: UUID;
  external_id?: string | null;
  title: string;
  severity: Severity;
  status: IncidentStatus;
  affected_services: string[];
  started_at: string;
  resolved_at?: string | null;
  created_at: string;
}

export interface IncidentEvent {
  id: UUID;
  incident_id: UUID;
  event_type: string;
  content: string;
  metadata: Record<string, unknown>;
  occurred_at: string;
}

export type PostmortemStatus = "draft" | "published";

export interface Postmortem {
  id: UUID;
  incident_id: UUID;
  tenant_id: UUID;
  content: PostmortemContent | Record<string, unknown>;
  status: PostmortemStatus;
  created_at: string;
  updated_at: string;
}

export interface PostmortemContent {
  summary?: string;
  timeline?: { time: string; event: string; source: string }[];
  root_cause?: string;
  contributing_factors?: string[];
  impact?: {
    duration_mins?: number;
    affected_users_estimate?: number;
    services?: string[];
  };
  action_items?: {
    owner: string;
    task: string;
    priority: string;
    due_date?: string | null;
  }[];
  lessons_learned?: string;
}

/** Source citation emitted by the backend at end-of-stream. */
export interface ChunkSource {
  chunk_id: UUID;
  document_id: UUID;
  content: string;
  doc_type: string;
  score: number;
}

/** SSE event shapes from /api/v1/query. */
export type StreamEvent =
  | { type: "token"; content: string }
  | { type: "done"; sources: ChunkSource[] }
  | { type: "error"; message: string };
