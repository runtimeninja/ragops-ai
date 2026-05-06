"use client";

import { useState } from "react";
import { Save, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import type { Postmortem, PostmortemContent } from "@/lib/types";

interface Props {
  postmortem: Postmortem;
}

const SECTIONS: { key: keyof PostmortemContent; label: string; placeholder: string }[] = [
  { key: "summary", label: "Summary", placeholder: "What happened, in one paragraph." },
  { key: "root_cause", label: "Root cause", placeholder: "What ultimately caused the outage." },
  { key: "lessons_learned", label: "Lessons learned", placeholder: "What we'd do differently." },
];

/**
 * Section-block editor. Each text section is independently editable. A real
 * implementation would also render Timeline + Action Items + Impact as
 * structured blocks; for now they're shown read-only as JSON. Save is
 * client-only — `PUT /v1/postmortems/:id` lands in a later iteration.
 */
export function PostmortemEditor({ postmortem }: Props) {
  const initial = (postmortem.content as PostmortemContent) || {};
  const [content, setContent] = useState<PostmortemContent>(initial);

  function update<K extends keyof PostmortemContent>(key: K, value: PostmortemContent[K]) {
    setContent((c) => ({ ...c, [key]: value }));
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-2">
        <Badge variant={postmortem.status === "published" ? "success" : "outline"}>
          {postmortem.status}
        </Badge>
        <span className="text-xs text-muted-foreground">
          Last updated {new Date(postmortem.updated_at).toLocaleString()}
        </span>
      </div>

      {SECTIONS.map(({ key, label, placeholder }) => (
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
            <pre className="rounded-md bg-secondary/30 p-3 text-xs">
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

      <div className="flex gap-2">
        <Button disabled>
          <Save className="mr-2 h-4 w-4" /> Save (coming soon)
        </Button>
        <Button variant="outline" disabled>Publish</Button>
        <Button variant="ghost" disabled>Export PDF</Button>
      </div>
    </div>
  );
}
