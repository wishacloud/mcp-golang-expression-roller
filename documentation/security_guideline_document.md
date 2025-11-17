# Security Guidelines for `codeguide-starter-fullstack` as a BFF for a Golang MCP Service

This document describes security best practices and recommendations for using the `codeguide-starter-fullstack` Next.js template as a Backend‐for‐Frontend (BFF) to proxy and protect a Golang MCP (micro-calculator-plus) service. It aligns with security‐by‐design principles to ensure a robust, maintainable, and secure client‐facing application.

---

## 1. Security by Design

- **Embed security early**: Review security requirements during design, not as an afterthought. Treat every feature (authentication, API routing, UI rendering) as a potential attack surface.  
- **Defense in Depth**: Layer controls (e.g., authentication → API proxy → Golang service) so that the compromise of one layer doesn’t breach the entire system.
- **Least Privilege**: Provide each component (Next.js processes, database users, Golang service) only the permissions it strictly needs.

## 2. Authentication & Access Control

### 2.1 Authentication (Better Auth)

- Enforce strong password policies: minimum length, complexity checks, and periodic rotation.  
- Store passwords with Argon2 or bcrypt + unique, per-user salts.  
- Protect session tokens:  
  - Use `HttpOnly`, `Secure` and `SameSite=strict` cookies.  
  - Rotate session identifiers on privilege elevation.  
  - Enforce idle and absolute session timeouts.  
- Consider enabling Multi-Factor Authentication (MFA) for elevated operations.

### 2.2 Authorization (RBAC)

- Define clear roles (e.g., `user`, `admin`).  
- Implement server-side role checks in Next.js Route Handlers before proxying requests to the Golang service.  
- Never trust client-supplied role or scope claims.

## 3. Secure API Integration (BFF Layer)

- **Route Handlers as Proxy**: Use Next.js App Router `/app/api/*/route.ts` to authenticate, authorize, and sanitize requests before forwarding to Golang.  
- **HTTPS Only**: Mandate TLS 1.2+ on both client→Next.js and Next.js→Golang channels.  
- **Rate Limiting & Throttling**: Implement per-user or per-IP throttles in the BFF to mitigate brute-force and DoS attempts.  
- **CORS**: Restrict `Access-Control-Allow-Origin` to trusted domains.  
- **API Versioning**: Namespace your routes (e.g., `/api/v1/mcp/`) to allow safe evolution.

## 4. Input Validation & Output Encoding

- **Server-Side Validation**: Validate all request payloads in Route Handlers using a strict schema (e.g., `zod`, `Joi`). Reject unexpected fields.  
- **Prevent Injection**: Do not interpolate user input into shell commands, SQL strings, or HTML templates.  
- **Output Encoding**: When rendering user‐controlled data in React, rely on JSX escaping. For any raw HTML, use a vetted sanitizer (e.g., `DOMPurify`).

## 5. Data Protection & Privacy

- **Encryption in Transit and At Rest**:  
  - Use TLS for all network calls.  
  - Enable Transparent Data Encryption (TDE) or pgcrypto for PostgreSQL if supported.  
- **Secrets Management**:  
  - Do not commit `.env` or secrets to Git.  
  - Use a vault (e.g., AWS Secrets Manager, HashiCorp Vault) or CI/CD secrets store.  
- **Minimize PII**: Store only necessary user data (e.g., username, roles). Mask or truncate sensitive fields in logs.

## 6. Web Application Security Hygiene

- **CSRF Protection**: Use built-in Next.js CSRF defenses or inject anti-CSRF tokens into all state-changing forms and fetch requests.  
- **Security Headers**: Configure the following via Next.js middleware or your web server:  
  - `Strict-Transport-Security: max-age=63072000; includeSubDomains; preload`  
  - `Content-Security-Policy`: restrict script and style sources, disallow `unsafe-inline`.  
  - `X-Content-Type-Options: nosniff`  
  - `X-Frame-Options: DENY`  
  - `Referrer-Policy: no-referrer-when-downgrade`  
- **Secure Cookies**: set `Secure`, `HttpOnly`, `SameSite=Strict` on all session or auth cookies.  
- **Subresource Integrity (SRI)**: When loading third-party scripts/styles, include integrity hashes.

## 7. Infrastructure & Deployment

- **Docker Hardening**:  
  - Run containers as non-root users.  
  - Disable unused capabilities and mount secrets via Docker secrets or in-memory volumes.  
- **Server Configuration**:  
  - Disable directory listing, remove default pages, and restrict SSH and database ports via firewall.  
  - Enforce TLS only (disable SSLv3, TLS1.0/1.1).  
- **Logging & Monitoring**:  
  - Centralize logs with redaction of sensitive data.  
  - Alert on anomalies, high error rates, or unusual traffic patterns.

## 8. Dependency Management

- **Lockfiles**: Commit `package-lock.json`/`yarn.lock` to ensure deterministic installs.  
- **Vulnerability Scanning**: Integrate SCA (e.g., Dependabot, Snyk) in CI to catch CVEs in transitive dependencies.  
- **Minimal Footprint**: Remove unused dependencies and audit `shadcn/ui` components and Drizzle plugins for security advisories.

## 9. CI/CD & Testing Security

- **Automated Tests**:  
  - Unit test input validation, authentication flows, and custom Route Handler logic.  
  - Integration test the end-to-end BFF → Golang flow (using test credentials and a sandbox endpoint).  
- **Pipeline Hardening**:  
  - Require signed commits, protected branches, and review approvals.  
  - Use separate build agents with least privileges.  
  - Store build secrets in a secure vault; avoid printing them in logs.

---

### Conclusion
By following these guidelines, you ensure that your `codeguide-starter-fullstack` frontend and BFF layer are built with robust, layered security controls. This allows your Golang MCP service to operate behind a hardened proxy, safeguarding user data, protecting against common web threats, and enabling a secure, maintainable full-stack architecture.