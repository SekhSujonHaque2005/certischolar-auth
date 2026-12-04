# CertiScholar Auth Gateway (`certischolar-auth`)

[![Live Auth](https://img.shields.io/badge/Live_Gateway-auth.certischolar.company-0f766e?style=for-the-badge)](https://auth.certischolar.company/login)
[![Go 1.26](https://img.shields.io/badge/Go-1.26-00add8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Security](https://img.shields.io/badge/OIDC-PKCE_S256_+_Turnstile-111827?style=for-the-badge)](https://openid.net/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)

`certischolar-auth` is the **Go Authentication Gateway** for the CertiScholar platform (following **CS-SRS-002 v3.2, ADR-004**). It serves role-aware sign-in, registration, password reset, and staff invitation activation pages, verifies Cloudflare Turnstile bot protection, runs OIDC authorization code flow with PKCE S256, maintains 15-minute revocable sessions in Redis, and exchanges HTTP-only browser cookies for short-lived portal JWT assertions validated by `certischolar-core`.

Note: Clicking the preview image below opens the live authentication portal at `auth.certischolar.company` in the current tab (use `Ctrl + Click` or middle-click to open in a new tab).

[![CertiScholar Auth Gateway Sign-In UI](docs/screenshots/auth-login.png)](https://auth.certischolar.company/login)

---

## Table of Contents

- [Why This Service Exists](#why-this-service-exists)
- [Authentication Flow](#authentication-flow)
- [Routes and Endpoints](#routes-and-endpoints)
- [Security Guarantees](#security-guarantees)
- [Technology Stack](#technology-stack)
- [Quick Start (Local Preview)](#quick-start-local-preview)
- [Environment Variables](#environment-variables)
- [Cloudflare Staging Deployment](#cloudflare-staging-deployment)
- [Project Structure](#project-structure)
- [Verification](#verification)
- [Contributing](#contributing)
- [License](#license)

---

## Why This Service Exists

Separating authentication into a hardened Go gateway keeps identity tokens, Cloudflare Turnstile siteverify calls, OIDC state/nonce stores, and session revocation out of browser bundle JavaScript and isolates session handling from Django business logic.

---

## Authentication Flow

```mermaid
sequenceDiagram
    participant User as User Browser
    participant Auth as certischolar-auth (:8080)
    participant Edge as Cloudflare Turnstile / IdP
    participant Redis as Redis Session Store
    participant Core as certischolar-core (:8000)

    User->>Auth: Open /login or /accept-invitation
    User->>Auth: Submit Credentials + Turnstile Token (or OIDC Start)
    Auth->>Edge: Verify Turnstile / Exchange OIDC Code (PKCE S256)
    Auth->>Core: Validate User / Accept Staff Invite (/internal/v1/auth/*)
    Auth->>Redis: Store 15-min Session Cookie (Secure, HttpOnly)
    User->>Auth: GET /v1/auth/portal-token?portal=<role>
    Auth-->>User: Short-lived Signed Portal JWT Assertion (5 min)
    User->>Core: REST Requests (Authorization: Bearer <assertion>)
```

---

## Routes and Endpoints

| Route | Purpose |
| :--- | :--- |
| `GET /login` | Render the role-scoped production sign-in page |
| `GET /accept-invitation` | Render staff account activation (`email`, 8-char `invite_code`, name, password) |
| `POST /v1/auth/oidc/start` | Verify Turnstile and initiate OIDC PKCE flow |
| `GET /v1/auth/oidc/callback` | Redeem authorization code, check `acr`/`groups`, issue gateway session |
| `POST /v1/auth/login` | Turnstile-checked credential sign-in routed via Core internal auth |
| `POST /v1/auth/register` | Eligible student/agency account creation with notice versioning |
| `POST /v1/auth/accept-invitation` | Activate invited reviewer/committee accounts with verification code |
| `GET /v1/auth/session` | Inspect active browser gateway session |
| `GET /v1/auth/portal-token?portal=<role>` | Exchange gateway cookie for a Core-validated portal assertion |
| `POST /v1/auth/logout` | Revoke Redis gateway session and notify Core revocation log |
| `GET /healthz`, `GET /readyz` | Liveness and Redis + Core readiness probes |

---

## Security Guarantees

- **Bot & Replay Protection**: Requires Cloudflare Turnstile Siteverify pass on `login`, `register`, and `accept_invitation`; Redis prevents token replay across gateway replicas.
- **OIDC PKCE S256**: Enforces single-use browser-bound `state`, `nonce`, `max_age=0`, verified email, `OIDC_REQUIRED_ACR`, and unambiguous administrator-managed `groups` claims.
- **Revocable Sessions & Lockouts**: Holds gateway sessions in Redis (`15 min` lifetime, host-only `Secure`, `HttpOnly` cookie), issues `5 min` assertions, locks password attempts for 15 minutes after 5 consecutive failures, and invalidates prior assertions on logout or password reset.
- **Role & Tenant Isolation**: Currently scopes OIDC sign-in to the LPU pilot tenant (`lpu-main`) while requiring explicit invitation + 8-character code validation on `/accept-invitation`.

---

## Technology Stack

| Layer | Technology |
| :--- | :--- |
| Language & HTTP | Go 1.26 (`net/http`, standard library router & static embed) |
| Security & Tokens | OIDC PKCE S256, HMAC JWT portal assertions, Cloudflare Turnstile Siteverify |
| State Store & Testing | Redis (`miniredis/v2` for unit tests), Docker, Cloudflare Tunnel |

---

## Quick Start (Local Preview)

```powershell
$env:AUTH_MODE = 'development'
go run ./cmd/server
```
Open `http://localhost:8080`. Development preview binds to loopback by default, using sample accounts and an ephemeral signing key (no Redis required).

---

## Environment Variables

| Variable | Description |
| :--- | :--- |
| `AUTH_PUBLIC_ORIGIN` | Public HTTPS origin (`https://auth.certischolar.company`) |
| `PUBLIC_SITE_URL` | Public web origin (`https://certischolar.company`) |
| `*_PORTAL_URL` | Deployed portal origins (`STUDENT_`, `REVIEWER_`, `COMMITTEE_`, `ADMIN_`, `AGENCY_`) |
| `TURNSTILE_SITE_KEY` | Public Cloudflare Turnstile widget key |
| `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_REQUIRED_ACR`, `OIDC_ROLE_GROUPS` | Identity Provider OIDC discovery, client, assurance claim, and group-to-role map |
| `CORE_INTERNAL_URL` | Internal Core REST URL for credential, invite, and revocation callbacks |
| `AUTH_SECRETS_DIR` | Directory holding secret files (`oidc_client_secret`, `turnstile_secret_key`, `auth_redis_url`, `core_internal_secret`, `auth_jwt_secret`, `tunnel_token`) |

---

## Cloudflare Staging Deployment

1. Register a confidential OIDC web client (`redirect_uri`: `https://<auth-host>/v1/auth/oidc/callback`, `client_secret_basic`, PKCE enabled, phishing-resistant MFA such as passkey/hardware key) and align `OIDC_REQUIRED_ACR`, `auth_time`, `email_verified`, and immutable `groups`.
2. Provision a hostname-restricted managed Turnstile widget ([Turnstile docs](https://developers.cloudflare.com/turnstile/get-started/)).
3. Terminate ingress through a Cloudflare Tunnel pointing to `http://auth:8080`, preserving the public `Host` header and enforcing HTTPS.
4. Enable Cloudflare WAF rate limiting on `POST /v1/auth/oidc/start`, URL normalization, and Cache Bypass across the auth hostname, plus Cloudflare Access MFA on staff portal hostnames.
5. Configure TLS Redis (`rediss://`) without eviction, mount secrets readable by UID `65532`, share a parent domain with all portals so host-only cookies exchange cleanly, and deploy with:

```sh
docker compose --env-file .env.cloudflare -f compose.cloudflare.yml config --quiet
docker compose --env-file .env.cloudflare -f compose.cloudflare.yml up -d --build
```

Verify role isolation, rejection of weak `acr` claims, cross-tenant rejection, and logout/password-reset revocation against Core as evidence for `AT-FR-004`.

---

## Project Structure

```text
certischolar-auth/
├── cmd/server/             # Entrypoint for Go HTTP/HTTPS gateway
├── internal/
│   ├── auth/               # Session, JWT assertions, Turnstile, OIDC handlers
│   ├── identity/           # Core client, login/register/invite handlers + tests
│   ├── tenant/             # Portal URL & origin routing validation
│   └── web/                # Embedded index.html, app.js, static auth UI assets
├── compose.cloudflare.yml  # Hardened Cloudflare Tunnel + secret mount deployment
├── Dockerfile              # Non-root production container build
├── .env.example            # Production configuration template
└── go.mod                  # Go 1.26 dependencies
```

---

## Verification

```bash
go test ./...
```

---

## Contributing

1. Run `go test ./...` across `cmd/server`, `internal/auth`, `internal/identity`, `internal/tenant`, and `internal/web` after any route, UI, or Core client change.
2. Never log Turnstile tokens, callback query strings, cookies, or secrets.
3. Update static UI assets in `internal/web/static/` cleanly with `aria-live` status feedback and zero emoji.

---

## License

Released under the [MIT License](LICENSE). See the root [CertiScholar Workspace README](https://github.com/SekhSujonHaque2005/workspace-CertiScholar-) for sibling services.
