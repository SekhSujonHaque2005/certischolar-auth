# CertiScholar Auth

The Go gateway signs users in through a maintained OpenID Connect identity provider, following the direction of CS-SRS-002 v3.2, ADR-004. Institutional provider selection and federation remain open under D-02. The gateway serves a browser login, checks Cloudflare Turnstile, validates IdP identity and assurance claims, and issues a revocable browser session.

## Local preview

```powershell
$env:AUTH_MODE = 'development'
go run ./cmd/server
```

Open [localhost:8080](http://localhost:8080). This mode binds to loopback by default and uses in-memory sample accounts and a signing key generated at startup. The root Compose file also publishes the preview only on host loopback.

## Production sign-in

- The server requires Turnstile Siteverify success for the configured hostname and `login` action. Redis prevents duplicate challenge redemption across gateway replicas. Verification or state-store errors stop sign-in.
- OIDC uses authorization code flow with PKCE S256, browser-bound single-use state, nonce, and fresh authentication. The gateway checks the signed ID token's issuer, audience, expiry, verified email, and configured `acr` before mapping an IdP-managed group to a role. Ambiguous role assignments are denied.
- The gateway holds a browser session in Redis for up to 15 minutes and uses a host-only, Secure, HttpOnly cookie. Logout and session replacement require Core to acknowledge revocation. A password reset invalidates assertions minted from previous gateway sessions.
- Staff sign-in and recovery use the institutional IdP. The connected Core configuration also supports the approved password workflow for eligible student and agency accounts. Five consecutive failures temporarily disable password sign-in for that account for 15 minutes. Password recovery remains available.
- Portal links carry the destination only. Portal builds request a role-bound assertion using credentialed requests over HTTPS. Gateway assertions last up to five minutes, and Core checks the active user, role, tenant, and session on each protected request. The gateway currently scopes OIDC sign-in to the LPU pilot tenant (`lpu-main`).

| Route | Purpose |
| --- | --- |
| `GET /login` | Render the production sign-in page |
| `POST /v1/auth/oidc/start` | Verify Turnstile and start OIDC |
| `GET /v1/auth/oidc/callback` | Redeem the authorization code and issue the gateway session |
| `GET /v1/auth/session` | Inspect the current browser session |
| `GET /v1/auth/portal-token?portal=<role>` | Exchange the gateway session for a Core-validated portal assertion |
| `POST /v1/auth/logout` | Revoke the current browser session |
| `GET /healthz`, `GET /readyz` | Liveness and Redis and Core readiness |

## Cloudflare staging deployment

1. Create a confidential OIDC web client with the exact redirect URI `https://<auth-host>/v1/auth/oidc/callback` and the `client_secret_basic` token endpoint authentication method. Enable code flow with PKCE and configure the provider to require a phishing-resistant factor, such as a passkey or hardware security key. Map the provider's exact signed assurance value to `OIDC_REQUIRED_ACR`. Confirm that the provider returns `acr`, `auth_time` for `max_age=0`, `email_verified`, and an administrator-managed `groups` claim in the ID token for the configured client. Use immutable group IDs and scope app assignments at the IdP.
2. Create a managed Turnstile widget restricted to the auth hostname. Keep separate Cloudflare widgets and provider clients for staging and production. [Cloudflare Turnstile setup](https://developers.cloudflare.com/turnstile/get-started/)
3. Create a remotely managed Cloudflare Tunnel. Publish the auth hostname to `http://auth:8080` on the Compose network and preserve the public Host header. Redirect HTTP to HTTPS at the edge. Keep inbound access to the gateway closed. [Cloudflare Tunnel](https://developers.cloudflare.com/tunnel/) · [Tunnel tokens](https://developers.cloudflare.com/tunnel/reference/tunnel-tokens/)
4. On the auth hostname, enable managed WAF rules available on the zone plan and add a rate limit for OIDC starts. Enable URL normalization for incoming requests and traffic to the origin. Use the rule below and count by visitor IP. Use a Block action with a threshold and window tuned against staging traffic, including campus NAT. Apply a cache bypass rule for the entire auth hostname. [URL normalization](https://developers.cloudflare.com/rules/normalization/) · [WAF rate limiting](https://developers.cloudflare.com/waf/rate-limiting-rules/) · [Cache eligibility](https://developers.cloudflare.com/cache/how-to/cache-rules/settings/)
5. Apply Cloudflare Access to the separate admin, reviewer, and committee portal hostnames with explicit staff groups and security-key MFA. Keep application-side role and tenant authorization on each protected portal. [Cloudflare Access MFA](https://developers.cloudflare.com/cloudflare-one/access-controls/policies/mfa-requirements/)

```text
(http.host eq "auth.example.org" and http.request.method eq "POST" and
 http.request.uri.path eq "/v1/auth/oidc/start")
```

Copy [.env.example](.env.example) to a deployment environment file and replace its example values. Use a dedicated, authenticated Redis 6.2+ endpoint with certificate-verified TLS and no public ingress. Provide its URL in `auth_redis_url` using `rediss://`. Use the two separate secret files `core_internal_secret` and `auth_jwt_secret` for Core service calls and portal assertion signing. Set the corresponding `CORE_INTERNAL_SECRET` and `AUTH_JWT_SECRET` in Core. Set Core's `AUTH_PORTAL_ISSUER` to the exact `AUTH_PUBLIC_ORIGIN` and configure the same `OIDC_REQUIRED_ACR` in both services. Place the runtime secret files outside the repository and make them readable by container UID `65532` on the Linux host.

```sh
docker compose --env-file .env.cloudflare -f compose.cloudflare.yml config --quiet
docker compose --env-file .env.cloudflare -f compose.cloudflare.yml up -d --build
```

Set `VITE_AUTH_PORTAL_URL` to the deployed HTTPS auth origin on the public site and all five portal builds. The Auth and portal hostnames must share the same HTTPS site so the browser can send the host-only session cookie to Auth. Deploy compatible Core and Auth versions together. Existing gateway sessions issued before the assertion contract change require a new sign-in.

In staging, verify that each role reaches its intended portal, weaker IdP assurance is denied, and cross-tenant requests are rejected. Verify logout and password reset against a previously issued assertion, including a Core outage followed by a logout retry. Capture this with the institutional IdP and WAF controls as evidence for AT-FR-004. Keep callback query strings, cookies, and secrets out of log exports.
