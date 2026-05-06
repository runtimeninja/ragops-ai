/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  // Standalone output produces a self-contained .next/standalone directory
  // we can drop into a tiny runtime image (no node_modules required).
  output: "standalone",
  // The dashboard hits /api/proxy/* which forwards to the Go backend with the
  // user's Auth0 access token attached server-side. Keeping the access token
  // out of client JS removes a class of XSS escalations.
  async rewrites() {
    return [];
  },
  experimental: {
    // SSE proxying through API routes works fine without this, but enabling
    // it gives us better Web Streams support on Node 18+.
    serverActions: {
      bodySizeLimit: "10mb",
    },
  },
  // Don't ship sourcemaps in prod; ship them via separate observability tools.
  productionBrowserSourceMaps: false,
};

export default nextConfig;
