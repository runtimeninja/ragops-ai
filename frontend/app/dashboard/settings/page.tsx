import { getSession } from "@auth0/nextjs-auth0";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";

/**
 * Settings stub. The sidebar links here, so we render a minimal account /
 * tenant info page instead of 404. Real settings (API keys, integrations,
 * billing, members) land alongside `/v1/users/me` and `/v1/tenants/me` —
 * tracked separately as Phase 2H+.
 */
export default async function SettingsPage() {
  const session = await getSession();
  const user = session?.user;

  return (
    <div className="container max-w-3xl py-8">
      <div className="mb-6">
        <h1 className="text-2xl font-bold tracking-tight">Settings</h1>
        <p className="text-sm text-muted-foreground">
          Account and tenant information.
        </p>
      </div>

      <Card className="mb-4">
        <CardHeader>
          <CardTitle>Profile</CardTitle>
          <CardDescription>From your Auth0 identity</CardDescription>
        </CardHeader>
        <CardContent className="space-y-3 text-sm">
          <Row label="Email" value={user?.email ?? "—"} />
          <Row label="Name" value={user?.name ?? "—"} />
          <Row label="Auth0 sub" value={(user?.sub as string) ?? "—"} mono />
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Tenant</CardTitle>
          <CardDescription>Workspace this account belongs to</CardDescription>
        </CardHeader>
        <CardContent className="space-y-3 text-sm">
          <Row label="Name" value="Acme Corp" />
          <div className="flex items-center justify-between">
            <span className="text-muted-foreground">Plan</span>
            <Badge variant="outline">free</Badge>
          </div>
          <p className="pt-2 text-xs text-muted-foreground">
            API keys, integrations, members, and billing are coming soon.
          </p>
        </CardContent>
      </Card>
    </div>
  );
}

function Row({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div className="flex items-center justify-between gap-4">
      <span className="text-muted-foreground">{label}</span>
      <span className={mono ? "truncate font-mono text-xs" : "truncate"}>{value}</span>
    </div>
  );
}
