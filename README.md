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
- The gateway holds the session in Redis for up to 15 minutes. The browser receives a host-only, Secure, HttpOnly cookie. Logout revokes that gateway session. Reauthentication replaces the current browser session. An IdP-side account or group change can take up to the session lifetime to affect an existing gateway session.
- Enrollment, authenticator recovery, institutional identity proofing, and DPDP consent records belong to the approved enrollment and IdP workflows. In production, `/register` leads to sign-in for provisioned accounts.
- Portal links contain no credentials. Each destination must enforce its own IdP session and server-side role and tenant authorization. The current production gateway is scoped to the LPU pilot tenant (`lpu-main`). Portal session integration and CS-SRS-002 AT-FR-004 evidence for token rotation and account lockout remain pending.

| Route | Purpose |
| --- | --- |
| `GET /login` | Render the production sign-in page |
| `POST /v1/auth/oidc/start` | Verify Turnstile and start OIDC |
| `GET /v1/auth/oidc/callback` | Redeem the authorization code and issue the gateway session |
| `GET /v1/auth/session` | Inspect the current browser session |
| `POST /v1/auth/logout` | Revoke the current browser session |
| `GET /healthz`, `GET /readyz` | Liveness and Redis readiness |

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

Copy [.env.example](.env.example) to a deployment environment file and replace its example values. Use a dedicated, authenticated Redis 6.2+ endpoint with certificate-verified TLS and no public ingress. Provide its URL in `auth_redis_url` using `rediss://`. Inject the OIDC client secret, Turnstile secret, Redis URL, and Tunnel token as read-only files from the deployment secret manager. Place those files outside the repository and make them readable by container UID `65532` on the Linux host. The Compose service mounts only the secrets it uses.

```sh
docker compose --env-file .env.cloudflare -f compose.cloudflare.yml config --quiet
docker compose --env-file .env.cloudflare -f compose.cloudflare.yml up -d --build
```

Set `VITE_AUTH_PORTAL_URL` on the public site's build to the deployed HTTPS auth origin. In staging, verify with provisioned identities that each role reaches its intended portal, a weaker IdP assurance is denied, logout invalidates the gateway session, the origin is inaccessible directly, WAF controls are active, and the auth hostname serves no cached login or session responses. Check Cloudflare security events, Turnstile analytics, IdP audit events, and gateway dependency warnings during rollout. Keep callback query strings, cookies, and secrets out of log exports. Update the pinned Go and cloudflared image digests as security fixes become available. Roll back to a previously verified production image or take the auth hostname out of service if needed.
