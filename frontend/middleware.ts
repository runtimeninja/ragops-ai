import { withMiddlewareAuthRequired } from "@auth0/nextjs-auth0/edge";

/**
 * Edge middleware: enforce auth on every /dashboard/* route at the network
 * boundary so unauthenticated requests never reach React rendering.
 *
 * Public routes (/, /api/auth/*, /api/proxy/* — the proxy enforces its own
 * auth) are not matched by the matcher below.
 */
export default withMiddlewareAuthRequired();

export const config = {
  matcher: ["/dashboard/:path*"],
};
