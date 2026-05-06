import type { Metadata } from "next";
import { UserProvider } from "@auth0/nextjs-auth0/client";
import "./globals.css";

export const metadata: Metadata = {
  title: "IncidentIQ — AI incident response",
  description:
    "Real-time RAG over your runbooks, postmortems, and logs. Resolve incidents faster with context-aware answers grounded in your team's history.",
  icons: { icon: "/favicon.ico" },
};

/**
 * Root layout. UserProvider exposes the Auth0 session to client components
 * via useUser(). Everything renders under `class="dark"` because the design
 * is dark-first; we don't ship a light theme.
 */
export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" className="dark">
      <body className="min-h-screen bg-background text-foreground antialiased">
        <UserProvider>{children}</UserProvider>
      </body>
    </html>
  );
}
