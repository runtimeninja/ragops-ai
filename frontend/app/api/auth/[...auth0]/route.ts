import { handleAuth, handleLogin } from "@auth0/nextjs-auth0";

/**
 * Auth0 routes:
 *   /api/auth/login    → redirect to Auth0 Universal Login (with audience set
 *                        so the access token works against our API)
 *   /api/auth/logout   → clear the session and redirect to Auth0 logout
 *   /api/auth/callback → exchange the auth code for tokens, set session cookie
 *   /api/auth/me       → return the user profile
 *
 * The audience param is critical: without it, Auth0 issues an opaque token
 * useful only for /userinfo, not for calling our backend. Setting it forces
 * an RS256 JWT signed for our API.
 */
export const GET = handleAuth({
  login: handleLogin({
    authorizationParams: {
      audience: process.env.AUTH0_AUDIENCE,
      scope: "openid profile email offline_access",
    },
    returnTo: "/dashboard",
  }),
});
