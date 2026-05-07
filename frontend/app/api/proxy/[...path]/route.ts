import { getAccessToken, withApiAuthRequired } from "@auth0/nextjs-auth0";
import type { NextRequest } from "next/server";

const BACKEND_URL = process.env.BACKEND_URL ?? "http://api:8080";

/**
 * Catch-all proxy from the browser to the Go API. Inspired by oauth2-proxy:
 * the access token never leaves the server, eliminating an XSS escalation
 * path while still allowing the SPA to call protected endpoints.
 *
 *   browser          Next.js (this route)              Go api
 *   ─────── /api/proxy/v1/query ──→  + Bearer token  ──→  /api/v1/query
 *
 * The handler streams the response body straight through, so SSE keeps
 * working without buffering.
 */
async function proxy(
  req: NextRequest,
  ctx: { params?: Record<string, string | string[]> }
): Promise<Response> {
  let accessToken: string | undefined;
  try {
    ({ accessToken } = await getAccessToken());
  } catch (err) {
    return Response.json(
      { error: "no_access_token", message: String(err) },
      { status: 401 }
    );
  }
  if (!accessToken) {
    return Response.json({ error: "no_access_token" }, { status: 401 });
  }

  const rawPath = ctx.params?.path;
  const pathSegments = Array.isArray(rawPath) ? rawPath : rawPath ? [rawPath] : [];
  const target = `${BACKEND_URL}/api/${pathSegments.join("/")}${req.nextUrl.search}`;

  // Copy headers selectively — strip cookies (they don't apply to backend)
  // and host (would conflict). Authorization is overwritten with the access token.
  const headers = new Headers();
  for (const [key, value] of req.headers) {
    const k = key.toLowerCase();
    if (k === "cookie" || k === "host" || k === "authorization") continue;
    headers.set(key, value);
  }
  headers.set("Authorization", `Bearer ${accessToken}`);

  const init: RequestInit & { duplex?: "half" } = {
    method: req.method,
    headers,
  };
  if (req.method !== "GET" && req.method !== "HEAD") {
    init.body = req.body as ReadableStream;
    // Node's undici fetch needs duplex for streaming request bodies.
    init.duplex = "half";
  }

  const upstream = await fetch(target, init);

  // Strip hop-by-hop headers; preserve everything else (incl. text/event-stream).
  const respHeaders = new Headers(upstream.headers);
  ["transfer-encoding", "connection", "keep-alive"].forEach((h) =>
    respHeaders.delete(h)
  );

  return new Response(upstream.body, {
    status: upstream.status,
    headers: respHeaders,
  });
}

export const GET = withApiAuthRequired(proxy);
export const POST = withApiAuthRequired(proxy);
export const PUT = withApiAuthRequired(proxy);
export const DELETE = withApiAuthRequired(proxy);
export const PATCH = withApiAuthRequired(proxy);
