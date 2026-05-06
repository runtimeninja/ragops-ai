import type { ReactNode } from "react";
import { getSession } from "@auth0/nextjs-auth0";
import { redirect } from "next/navigation";
import { Sidebar, MobileNav } from "@/components/dashboard/Sidebar";
import { TopBar } from "@/components/dashboard/TopBar";
import { IncidentBanner } from "@/components/dashboard/IncidentBanner";

/**
 * Dashboard layout — wraps every /dashboard/* route with sidebar + topbar +
 * active-incident banner. Auth is enforced first by middleware.ts (edge),
 * here we just bail if somehow the session is gone (race during refresh).
 */
export default async function DashboardLayout({
  children,
}: {
  children: ReactNode;
}) {
  const session = await getSession();
  if (!session?.user) {
    redirect("/api/auth/login");
  }

  // Tenant name placeholder — once /v1/users/me lands, fetch it server-side.
  const tenantName = "Acme Corp";

  return (
    <div className="flex min-h-screen">
      <Sidebar />
      <div className="flex min-w-0 flex-1 flex-col">
        <TopBar tenantName={tenantName} />
        <IncidentBanner />
        <main className="flex-1 overflow-x-hidden pb-20 md:pb-0">{children}</main>
      </div>
      <MobileNav />
    </div>
  );
}
