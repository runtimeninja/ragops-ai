"use client";

import { useState } from "react";
import { Loader2, Upload } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@radix-ui/react-label";
import { documents as documentsAPI } from "@/lib/api";
import type { SourceType } from "@/lib/types";

const SOURCE_TYPES: { value: SourceType; label: string }[] = [
  { value: "runbook", label: "Runbook" },
  { value: "postmortem", label: "Postmortem" },
  { value: "slack", label: "Slack export" },
  { value: "github", label: "GitHub doc" },
  { value: "upload", label: "Upload" },
  { value: "other", label: "Other" },
];

interface Props {
  onIndexed?: () => void;
}

/**
 * Single-page ingestion composer: drag-drop + manual paste + URL hint.
 * PDF parsing is server-side (TODO) — for now we accept .md/.txt/.html only.
 */
export function DocumentUploader({ onIndexed }: Props) {
  const [title, setTitle] = useState("");
  const [sourceType, setSourceType] = useState<SourceType>("runbook");
  const [sourceURL, setSourceURL] = useState("");
  const [content, setContent] = useState("");
  const [tags, setTags] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [dragOver, setDragOver] = useState(false);

  async function handleFile(file: File) {
    if (!file) return;
    if (file.size > 5 * 1024 * 1024) {
      setError("File too large (max 5 MB).");
      return;
    }
    const text = await file.text();
    setContent(text);
    if (!title) setTitle(file.name.replace(/\.[^.]+$/, ""));
  }

  async function submit() {
    setError(null);
    setSuccess(null);
    if (!title.trim() || !content.trim()) {
      setError("Title and content are required.");
      return;
    }
    setSubmitting(true);
    try {
      const tagList = tags
        .split(",")
        .map((t) => t.trim())
        .filter(Boolean);
      await documentsAPI.create({
        title: title.trim(),
        source_type: sourceType,
        source_url: sourceURL.trim() || undefined,
        content: content,
        service_tags: tagList.length > 0 ? tagList : undefined,
      });
      setSuccess("Queued for indexing — chunks will appear in a few seconds.");
      setTitle("");
      setSourceURL("");
      setContent("");
      setTags("");
      onIndexed?.();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="space-y-4">
      {/* Drag-drop zone */}
      <div
        onDragOver={(e) => {
          e.preventDefault();
          setDragOver(true);
        }}
        onDragLeave={() => setDragOver(false)}
        onDrop={(e) => {
          e.preventDefault();
          setDragOver(false);
          if (e.dataTransfer.files[0]) handleFile(e.dataTransfer.files[0]);
        }}
        className={`flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed p-6 text-sm transition-colors ${
          dragOver
            ? "border-primary bg-primary/5"
            : "border-border bg-card/30 hover:bg-card/50"
        }`}
      >
        <Upload className="h-6 w-6 text-muted-foreground" />
        <div className="text-center">
          <span className="font-medium">Drop a .md / .txt / .html file</span>
          <span className="block text-xs text-muted-foreground">
            or paste content below
          </span>
        </div>
        <label className="cursor-pointer text-xs text-primary hover:underline">
          <input
            type="file"
            accept=".md,.txt,.html,.markdown"
            className="hidden"
            onChange={(e) => e.target.files?.[0] && handleFile(e.target.files[0])}
          />
          Browse files
        </label>
      </div>

      <div className="grid gap-3 md:grid-cols-2">
        <div>
          <Label className="text-xs font-medium text-muted-foreground">Title</Label>
          <Input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="payment-service runbook"
            className="mt-1.5"
          />
        </div>
        <div>
          <Label className="text-xs font-medium text-muted-foreground">Source type</Label>
          <select
            value={sourceType}
            onChange={(e) => setSourceType(e.target.value as SourceType)}
            className="mt-1.5 w-full rounded-md border border-border bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            {SOURCE_TYPES.map((t) => (
              <option key={t.value} value={t.value}>{t.label}</option>
            ))}
          </select>
        </div>
        <div>
          <Label className="text-xs font-medium text-muted-foreground">Source URL (optional)</Label>
          <Input
            value={sourceURL}
            onChange={(e) => setSourceURL(e.target.value)}
            placeholder="https://confluence.example.com/..."
            className="mt-1.5"
          />
        </div>
        <div>
          <Label className="text-xs font-medium text-muted-foreground">Service tags (comma separated)</Label>
          <Input
            value={tags}
            onChange={(e) => setTags(e.target.value)}
            placeholder="payment-service, redis-cache"
            className="mt-1.5"
          />
        </div>
      </div>

      <div>
        <Label className="text-xs font-medium text-muted-foreground">Content</Label>
        <Textarea
          value={content}
          onChange={(e) => setContent(e.target.value)}
          placeholder="# Payment service runbook&#10;&#10;## When 504s spike..."
          className="mt-1.5 min-h-[200px] font-mono text-xs"
        />
      </div>

      {error && (
        <div className="rounded-md border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive">
          {error}
        </div>
      )}
      {success && (
        <div className="rounded-md border border-emerald-500/40 bg-emerald-500/10 p-3 text-sm text-emerald-300">
          {success}
        </div>
      )}

      <Button onClick={submit} disabled={submitting || !title.trim() || !content.trim()}>
        {submitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
        Index document
      </Button>
    </div>
  );
}
