import Link from "next/link";
import {
  ArrowRight,
  Brain,
  Database,
  FileText,
  GitBranch,
  Layers,
  Search,
  Shield,
  Zap,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";

/**
 * Marketing landing page. Public route — no auth required.
 * Sections: hero / features / how-it-works / pricing / footer.
 */
export default function LandingPage() {
  return (
    <main className="relative">
      {/* ── nav ───────────────────────────────────────────────────────── */}
      <nav className="sticky top-0 z-40 border-b border-border/60 bg-background/80 backdrop-blur-xl">
        <div className="container flex h-16 items-center justify-between">
          <Link href="/" className="flex items-center gap-2 font-semibold">
            <div className="flex h-8 w-8 items-center justify-center rounded-md bg-primary text-primary-foreground">
              <Zap className="h-4 w-4" />
            </div>
            <span>IncidentIQ</span>
          </Link>
          <div className="hidden items-center gap-6 md:flex">
            <Link href="#features" className="text-sm text-muted-foreground hover:text-foreground">Features</Link>
            <Link href="#how" className="text-sm text-muted-foreground hover:text-foreground">How it works</Link>
            <Link href="#pricing" className="text-sm text-muted-foreground hover:text-foreground">Pricing</Link>
          </div>
          <div className="flex items-center gap-2">
            <Button asChild variant="ghost" size="sm"><Link href="/api/auth/login">Sign in</Link></Button>
            <Button asChild size="sm"><Link href="/api/auth/login">Start free</Link></Button>
          </div>
        </div>
      </nav>

      {/* ── hero ──────────────────────────────────────────────────────── */}
      <section className="relative overflow-hidden border-b border-border/60">
        <div className="absolute inset-0 bg-grid opacity-30" aria-hidden />
        <div className="container relative py-24 md:py-32">
          <div className="mx-auto max-w-3xl text-center">
            <Badge variant="default" className="mb-6">RAG · Real-time · Production-grade</Badge>
            <h1 className="text-4xl font-bold tracking-tight md:text-6xl">
              Resolve incidents faster with{" "}
              <span className="bg-gradient-to-r from-violet-400 to-fuchsia-400 bg-clip-text text-transparent">
                AI-powered context
              </span>
            </h1>
            <p className="mx-auto mt-6 max-w-2xl text-lg text-muted-foreground">
              Stream Claude-powered answers grounded in your runbooks, postmortems,
              logs, and deploy history. Auto-draft postmortems on resolve. Built
              for on-call engineers who need answers <em>now</em>.
            </p>
            <div className="mt-8 flex flex-col items-center justify-center gap-3 sm:flex-row">
              <Button asChild size="lg">
                <Link href="/api/auth/login">
                  Start free trial <ArrowRight className="ml-2 h-4 w-4" />
                </Link>
              </Button>
              <Button asChild variant="outline" size="lg">
                <Link href="#how">See how it works</Link>
              </Button>
            </div>
            <p className="mt-4 text-xs text-muted-foreground">
              No credit card. Free for 1 user, 100 documents.
            </p>
          </div>

          {/* Demo preview placeholder */}
          <div className="mx-auto mt-16 max-w-5xl">
            <div className="rounded-xl border border-border bg-card/50 p-2 shadow-2xl">
              <div className="flex items-center gap-2 border-b border-border px-3 py-2">
                <div className="h-2.5 w-2.5 rounded-full bg-red-500/70" />
                <div className="h-2.5 w-2.5 rounded-full bg-yellow-500/70" />
                <div className="h-2.5 w-2.5 rounded-full bg-emerald-500/70" />
                <div className="ml-2 text-xs text-muted-foreground">incidentiq.app/dashboard/query</div>
              </div>
              <div className="grid gap-3 p-4 md:grid-cols-2">
                <div className="rounded-md border border-border bg-background/60 p-4">
                  <div className="mb-2 text-xs font-medium text-muted-foreground">Query</div>
                  <p className="text-sm leading-relaxed">
                    payment-service is returning 504s under load — what does the runbook say?
                  </p>
                </div>
                <div className="rounded-md border border-border bg-background/60 p-4">
                  <div className="mb-2 text-xs font-medium text-muted-foreground">Streaming response</div>
                  <p className="text-sm leading-relaxed">
                    Connection pool exhaustion is the usual cause. Steps:
                    <span className="block pl-4 text-muted-foreground">1. Scale to 6 replicas (k8s)</span>
                    <span className="block pl-4 text-muted-foreground">2. Bump Redis maxconns…</span>
                    <span className="ml-1 inline-block h-3 w-2 animate-pulse-glow bg-primary align-middle" />
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ── features ──────────────────────────────────────────────────── */}
      <section id="features" className="border-b border-border/60 py-20">
        <div className="container">
          <div className="mx-auto mb-12 max-w-2xl text-center">
            <h2 className="text-3xl font-bold tracking-tight md:text-4xl">Everything you need on-call</h2>
            <p className="mt-3 text-muted-foreground">
              Built around the three things engineers actually do during a live incident.
            </p>
          </div>
          <div className="grid gap-6 md:grid-cols-3">
            <FeatureCard
              icon={<Search className="h-5 w-5" />}
              title="Real-time RAG"
              body="Hybrid BM25 + vector search across your runbooks and postmortems. Cross-encoder reranking for relevance. Streaming answers in under a second."
            />
            <FeatureCard
              icon={<FileText className="h-5 w-5" />}
              title="Postmortem automation"
              body="On resolve, IncidentIQ pulls the timeline, similar past postmortems, and deploy history — drafts a structured postmortem ready for review in seconds."
            />
            <FeatureCard
              icon={<Database className="h-5 w-5" />}
              title="Knowledge indexing"
              body="Ingest from Confluence, Notion, GitHub, Slack exports, or paste. Smart chunking by document structure. New docs are searchable within seconds."
            />
          </div>
        </div>
      </section>

      {/* ── how it works ──────────────────────────────────────────────── */}
      <section id="how" className="border-b border-border/60 py-20">
        <div className="container">
          <div className="mx-auto mb-12 max-w-2xl text-center">
            <h2 className="text-3xl font-bold tracking-tight md:text-4xl">How it works</h2>
            <p className="mt-3 text-muted-foreground">From an alert to a useful answer in three steps.</p>
          </div>
          <div className="grid gap-6 md:grid-cols-3">
            <StepCard
              n={1}
              icon={<Layers className="h-5 w-5" />}
              title="Index"
              body="Upload runbooks, paste a Confluence URL, or wire up a Slack export. We chunk by structure (H2 sections, postmortem fields, log trace IDs)."
            />
            <StepCard
              n={2}
              icon={<Brain className="h-5 w-5" />}
              title="Ask"
              body="Hybrid retrieval surfaces the right chunks. The cross-encoder reranks. Claude streams the answer with inline source citations."
            />
            <StepCard
              n={3}
              icon={<GitBranch className="h-5 w-5" />}
              title="Resolve & learn"
              body="Mark the incident resolved → draft postmortem appears with timeline, root cause hypothesis, and action items prefilled."
            />
          </div>
        </div>
      </section>

      {/* ── pricing ───────────────────────────────────────────────────── */}
      <section id="pricing" className="border-b border-border/60 py-20">
        <div className="container">
          <div className="mx-auto mb-12 max-w-2xl text-center">
            <h2 className="text-3xl font-bold tracking-tight md:text-4xl">Simple pricing</h2>
            <p className="mt-3 text-muted-foreground">Start free. Upgrade when you outgrow it.</p>
          </div>
          <div className="grid gap-6 md:grid-cols-3">
            <PricingCard
              name="Free"
              price="$0"
              period="forever"
              features={["1 user", "100 documents", "1k queries/mo", "Community support"]}
              cta={<Button asChild className="w-full" variant="outline"><Link href="/api/auth/login">Get started</Link></Button>}
            />
            <PricingCard
              highlighted
              name="Pro"
              price="$49"
              period="per month"
              features={["10 users", "Unlimited documents", "20k queries/mo", "Auto postmortems", "Slack + GitHub integrations", "Priority support"]}
              cta={<Button asChild className="w-full"><Link href="/api/auth/login">Start free trial</Link></Button>}
            />
            <PricingCard
              name="Enterprise"
              price="Talk to us"
              period=""
              features={["Unlimited users", "On-prem deploy", "SSO + SCIM", "Audit log export", "Dedicated support"]}
              cta={<Button asChild className="w-full" variant="outline"><Link href="mailto:hello@incidentiq.dev">Contact sales</Link></Button>}
            />
          </div>
        </div>
      </section>

      {/* ── CTA ───────────────────────────────────────────────────────── */}
      <section className="border-b border-border/60 py-20">
        <div className="container">
          <div className="mx-auto max-w-2xl rounded-2xl border border-border bg-gradient-to-br from-violet-950/40 to-card p-10 text-center">
            <Shield className="mx-auto mb-4 h-10 w-10 text-primary" />
            <h2 className="text-2xl font-bold tracking-tight md:text-3xl">
              Stop pasting Datadog dashboards into Slack threads
            </h2>
            <p className="mt-3 text-muted-foreground">
              Your team&apos;s institutional knowledge already exists. IncidentIQ makes it
              answer questions during an outage.
            </p>
            <Button asChild size="lg" className="mt-6">
              <Link href="/api/auth/login">Start free trial <ArrowRight className="ml-2 h-4 w-4" /></Link>
            </Button>
          </div>
        </div>
      </section>

      {/* ── footer ────────────────────────────────────────────────────── */}
      <footer className="py-10">
        <div className="container flex flex-col items-center justify-between gap-3 text-xs text-muted-foreground md:flex-row">
          <div className="flex items-center gap-2">
            <div className="flex h-6 w-6 items-center justify-center rounded-md bg-primary text-primary-foreground">
              <Zap className="h-3 w-3" />
            </div>
            <span>© {new Date().getFullYear()} IncidentIQ</span>
          </div>
          <div className="flex gap-4">
            <Link href="#" className="hover:text-foreground">Privacy</Link>
            <Link href="#" className="hover:text-foreground">Terms</Link>
            <Link href="#" className="hover:text-foreground">Status</Link>
          </div>
        </div>
      </footer>
    </main>
  );
}

function FeatureCard({ icon, title, body }: { icon: React.ReactNode; title: string; body: string }) {
  return (
    <Card>
      <CardHeader>
        <div className="mb-3 flex h-10 w-10 items-center justify-center rounded-md bg-primary/10 text-primary">
          {icon}
        </div>
        <CardTitle>{title}</CardTitle>
        <CardDescription>{body}</CardDescription>
      </CardHeader>
    </Card>
  );
}

function StepCard({ n, icon, title, body }: { n: number; icon: React.ReactNode; title: string; body: string }) {
  return (
    <Card className="relative">
      <CardHeader>
        <div className="mb-3 flex items-center gap-3">
          <div className="flex h-10 w-10 items-center justify-center rounded-md bg-primary/10 text-primary">
            {icon}
          </div>
          <span className="text-xs font-mono text-muted-foreground">STEP {n}</span>
        </div>
        <CardTitle>{title}</CardTitle>
        <CardDescription>{body}</CardDescription>
      </CardHeader>
    </Card>
  );
}

function PricingCard({
  name, price, period, features, cta, highlighted,
}: {
  name: string;
  price: string;
  period: string;
  features: string[];
  cta: React.ReactNode;
  highlighted?: boolean;
}) {
  return (
    <Card className={highlighted ? "ring-1 ring-primary" : ""}>
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle>{name}</CardTitle>
          {highlighted && <Badge>Popular</Badge>}
        </div>
        <div className="mt-3 flex items-baseline gap-1">
          <span className="text-3xl font-bold">{price}</span>
          {period && <span className="text-sm text-muted-foreground">/ {period}</span>}
        </div>
      </CardHeader>
      <CardContent>
        <ul className="mb-6 space-y-2 text-sm">
          {features.map((f) => (
            <li key={f} className="flex items-start gap-2">
              <span className="mt-1 h-1 w-1 shrink-0 rounded-full bg-primary" />
              <span>{f}</span>
            </li>
          ))}
        </ul>
        {cta}
      </CardContent>
    </Card>
  );
}
