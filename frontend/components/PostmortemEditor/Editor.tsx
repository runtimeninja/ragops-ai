"use client";

import { useState } from "react";
import { Loader2, Save, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { postmortems as postmortemsAPI } from "@/lib/api";
import { exportPostmortemPDF } from "./pdf";
import type { Postmortem, PostmortemContent } from "@/lib/types";

interface Props {
  postmortem: Postmortem;
}

const TEXT_SECTIONS: { key: keyof PostmortemContent; label: string; placeholder: string }[] = [
  { key: "summary", label: "Summary", placeholder: "What happened, in one paragraph." },
  { key: "root_cause", label: "Root cause", placeholder: "What ultimately caused the outage." },
  { key: "lessons_learned", label: "Lessons learned", placeholder: "What we'd do differently." },
];

/**
 * Section-block editor. Save persists to PUT /v1/postmortems/:id; Publish
 * flips status to "published" via POST /:id/publish; Export PDF uses
 * @react-pdf/renderer client-side so the API stays stateless.
 */
export function PostmortemEditor({ postmortem: initialPm }: Props) {
  const [pm, setPm] = useState<Postmortem>(initialPm);
  const [content, setContent] = useState<PostmortemContent>(
    (initialPm.content as PostmortemContent) || {}
  );
  const [saving, setSaving] = useState(false);
  const [publishing, setPublishing] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [status, setStatus] = useState<{ kind: "ok" | "err"; msg: string } | null>(null);

  function update<K extends keyof PostmortemContent>(key: K, value: PostmortemContent[K]) {
    setContent((c) => ({ ...c, [key]: value }));
  }

  async function save() {
    setSaving(true);
    setStatus(null);
    try {
      const updated = await postmortemsAPI.update(pm.id, content, pm.status as "draft" | "published");
      setPm(updated);
      setStatus({ kind: "ok", msg: "Saved." });
    } catch (e) {
      setStatus({ kind: "err", msg: e instanceof Error ? e.message : String(e) });
    } finally {
      setSaving(false);
    }
  }

  async function publish() {
    setPublishing(true);
    setStatus(null);
    try {
      // Save current edits first so publish reflects what the user sees.
      await postmortemsAPI.update(pm.id, content, "draft");
      const updated = await postmortemsAPI.publish(pm.id);
      setPm(updated);
      setStatus({ kind: "ok", msg: "Published." });
    } catch (e) {
      setStatus({ kind: "err", msg: e instanceof Error ? e.message : String(e) });
    } finally {
      setPublishing(false);
    }
  }

  async function exportPdf() {
    setExporting(true);
    setStatus(null);
    try {
      await exportPostmortemPDF(pm, content);
    } catch (e) {
      setStatus({ kind: "err", msg: e instanceof Error ? e.message : String(e) });
    } finally {
      setExporting(false);
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-2">
        <Badge variant={pm.status === "published" ? "success" : "outline"}>
          {pm.status}
        </Badge>
        <span className="text-xs text-muted-foreground">
          Last updated {new Date(pm.updated_at).toLocaleString()}
        </span>
      </div>

      {TEXT_SECTIONS.map(({ key, label, placeholder }) => (
        <Card key={key}>
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle>{label}</CardTitle>
            <Button variant="ghost" size="sm" disabled>
              <Sparkles className="mr-2 h-3 w-3" /> Re-generate
            </Button>
          </CardHeader>
          <CardContent>
            <Textarea
              value={(content[key] as string) ?? ""}
              onChange={(e) => update(key, e.target.value as never)}
              placeholder={placeholder}
              className="min-h-[100px]"
            />
          </CardContent>
        </Card>
      ))}

      {content.timeline && content.timeline.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>Timeline</CardTitle>
          </CardHeader>
          <CardContent>
            <pre className="overflow-x-auto rounded-md bg-secondary/30 p-3 text-xs">
              {JSON.stringify(content.timeline, null, 2)}
            </pre>
          </CardContent>
        </Card>
      )}

      {content.action_items && content.action_items.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>Action items</CardTitle>
          </CardHeader>
          <CardContent>
            <ul className="space-y-2 text-sm">
              {content.action_items.map((a, i) => (
                <li key={i} className="rounded-md border border-border/60 p-3">
                  <div className="flex items-center gap-2">
                    <Badge variant="outline">{a.priority}</Badge>
                    <span className="font-medium">{a.task}</span>
                  </div>
                  <div className="mt-1 text-xs text-muted-foreground">
                    Owner: {a.owner || "—"}
                    {a.due_date && <> · Due {new Date(a.due_date).toLocaleDateString()}</>}
                  </div>
                </li>
              ))}
            </ul>
          </CardContent>
        </Card>
      )}

      {status && (
        <div
          className={
            status.kind === "ok"
              ? "rounded-md border border-emerald-500/40 bg-emerald-500/10 p-3 text-sm text-emerald-300"
              : "rounded-md border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive"
          }
        >
          {status.msg}
        </div>
      )}

      <div className="flex flex-wrap gap-2">
        <Button onClick={save} disabled={saving || publishing}>
          {saving ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : <Save className="mr-2 h-4 w-4" />}
          Save
        </Button>
        <Button variant="outline" onClick={publish} disabled={saving || publishing || pm.status === "published"}>
          {publishing && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
          {pm.status === "published" ? "Published" : "Publish"}
        </Button>
        <Button variant="ghost" onClick={exportPdf} disabled={exporting}>
          {exporting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
          Export PDF
        </Button>
      </div>
    </div>
  );
}
