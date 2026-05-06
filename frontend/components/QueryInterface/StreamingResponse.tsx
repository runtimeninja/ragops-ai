"use client";

import { useState } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { Prism as SyntaxHighlighter } from "react-syntax-highlighter";
import { vscDarkPlus } from "react-syntax-highlighter/dist/esm/styles/prism";
import { Copy, Check, ThumbsDown, ThumbsUp } from "lucide-react";
import { Skeleton } from "@/components/ui/skeleton";
import { Button } from "@/components/ui/button";

interface Props {
  response: string;
  isStreaming: boolean;
  error: string | null;
  hasSent: boolean;
}

export function StreamingResponse({ response, isStreaming, error, hasSent }: Props) {
  const [copied, setCopied] = useState(false);
  const [feedback, setFeedback] = useState<"up" | "down" | null>(null);

  function copy() {
    navigator.clipboard.writeText(response);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  if (!hasSent && !isStreaming) {
    return (
      <div className="flex h-full items-center justify-center p-8 text-center">
        <div className="max-w-md">
          <h3 className="text-lg font-semibold">Ask anything</h3>
          <p className="mt-2 text-sm text-muted-foreground">
            IncidentIQ pulls relevant chunks from your runbooks, postmortems, and logs,
            then streams a Claude-powered answer with inline source citations.
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="flex h-full flex-col p-6">
      <div className="flex-1 overflow-y-auto scrollbar-thin">
        {error && (
          <div className="rounded-md border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive">
            {error}
          </div>
        )}

        {!response && isStreaming && (
          <div className="space-y-2">
            <Skeleton className="h-4 w-3/4" />
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-5/6" />
            <Skeleton className="h-4 w-2/3" />
          </div>
        )}

        {response && (
          <div className="prose-incident animate-fade-in">
            <ReactMarkdown
              remarkPlugins={[remarkGfm]}
              components={{
                code({ className, children, ...props }) {
                  const match = /language-(\w+)/.exec(className || "");
                  const inline = !match;
                  return inline ? (
                    <code className={className} {...props}>{children}</code>
                  ) : (
                    <SyntaxHighlighter
                      // @ts-expect-error react-syntax-highlighter style typing
                      style={vscDarkPlus}
                      language={match![1]}
                      PreTag="div"
                      customStyle={{ margin: 0, fontSize: "0.75rem" }}
                    >
                      {String(children).replace(/\n$/, "")}
                    </SyntaxHighlighter>
                  );
                },
              }}
            >
              {response}
            </ReactMarkdown>
            {isStreaming && (
              <span className="ml-1 inline-block h-3 w-2 animate-pulse-glow bg-primary align-middle" />
            )}
          </div>
        )}
      </div>

      {response && !isStreaming && (
        <div className="mt-4 flex items-center gap-2 border-t border-border/60 pt-3">
          <Button variant="outline" size="sm" onClick={copy}>
            {copied ? <Check className="mr-2 h-3 w-3" /> : <Copy className="mr-2 h-3 w-3" />}
            {copied ? "Copied" : "Copy"}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setFeedback("up")}
            className={feedback === "up" ? "text-emerald-400" : ""}
            aria-label="Helpful"
          >
            <ThumbsUp className="h-3 w-3" />
          </Button>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setFeedback("down")}
            className={feedback === "down" ? "text-red-400" : ""}
            aria-label="Not helpful"
          >
            <ThumbsDown className="h-3 w-3" />
          </Button>
        </div>
      )}
    </div>
  );
}
