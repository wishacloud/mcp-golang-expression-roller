# Project Requirements Document (PRD)

## 1. Project Overview

This project uses the `codeguide-starter-fullstack` repository as the starting point for a user-facing web application that connects to a Golang-based MCP (Microservice Calculations & Processes) backend. It provides a preconfigured Next.js/TypeScript frontend with user authentication, theming, and a protected dashboard. On that dashboard, authenticated users can calculate mathematical expressions and roll dice via your Golang service.

By building on this template, we avoid reinventing common functionality—like signup/login, UI components, routing, and database setup—and focus entirely on integrating the Golang MCP service. Success is measured by a seamless end-to-end flow: secure login, intuitive inputs for expression and dice tools, reliable proxying through Next.js API routes, and clear display of results with minimal latency.

## 2. In-Scope vs. Out-of-Scope

In-Scope (Version 1.0):
- User signup, login, logout via Better Auth integration.
- Protected dashboard page within Next.js App Router.
- Expression calculator UI (input field + “Calculate” button).
- Dice roller UI (dice type selector + “Roll” button).
- Next.js API routes (`/api/mcp/calculate`, `/api/mcp/roll`) that proxy requests to the Golang MCP service.
- Drizzle ORM setup for user database (PostgreSQL) to store user profiles (optional: calculation history).
- Light/dark theme toggle via `next-themes` and Tailwind CSS.
- Docker Compose setup to launch Next.js frontend, PostgreSQL, and Golang service together.

Out-of-Scope (Deferred to Later Phases):
- Mobile app or native clients.
- Advanced analytics (charts or dashboards for past calculations).
- Role-based access control beyond basic authentication.
- Multi-tenant support or enterprise features.
- CI/CD pipelines and production deployment scripts (bootstrapped locally).
- Integration with payment or subscription services.

## 3. User Flow

When a new user visits the site, they land on the public homepage. They click “Sign Up” to create an account (email + password) or use “Log In” if they already have credentials. After authentication via Better Auth, they are redirected to a protected dashboard. A sidebar or header displays their username and a “Log Out” button, ensuring they can end their session at any time.

On the dashboard, two panels are presented side by side or stacked on mobile: one for expression calculation and one for dice rolling. In the expression panel, the user enters a formula (e.g., `10 * (5 - 2)`) and clicks “Calculate.” In the dice panel, they select a dice type (e.g., D6, D20) and click “Roll.” Each action sends a request to a Next.js API route, which then forwards it to the Golang server. The response appears below the input—showing the numeric result or the dice outcome—along with optional error messages if the service fails.

## 4. Core Features

- **Authentication**: Email/password signup and login via Better Auth; protects dashboard routes by server-side session checks.
- **Protected Dashboard**: Only accessible to authenticated users; shows greeting, theme toggle, and two tool panels.
- **Expression Calculator UI**: Input field with validation (non-empty, valid characters), “Calculate” button, result display or error message.
- **Dice Roller UI**: Dropdown selector for dice types (D4, D6, D8, D10, D12, D20), “Roll” button, random result display.
- **API Proxy Routes**: Next.js Route Handlers in `/app/api/mcp/calculate/route.ts` and `/app/api/mcp/roll/route.ts` that:
  - Validate session and input.
  - Forward requests to the Golang MCP service over HTTP.
  - Parse and sanitize the JSON response.
  - Return a structured JSON object to the frontend.
- **Database Integration**: Drizzle ORM with PostgreSQL for user profiles; optional history table for calculations.
- **Theming**: Light/dark mode toggle stored in local storage; applied via Tailwind CSS and `next-themes`.
- **Dockerized Setup**: `docker-compose.yaml` includes Next.js, PostgreSQL, and Golang service; one-command startup.

## 5. Tech Stack & Tools

- **Frontend**:
  - Next.js 15 with App Router (React 18, Server Components).
  - TypeScript for type safety.
  - Tailwind CSS v4 for utility-first styling.
  - `shadcn/ui` for prebuilt React components (inputs, buttons, cards, tables).
  - `next-themes` for theme management.
- **Backend (BFF Layer in Next.js)**:
  - Better Auth SDK for authentication and session management.
  - Route Handlers for API endpoints.
  - Drizzle ORM + PostgreSQL for user data.
- **Golang MCP Service**:
  - Exposed HTTP endpoints (e.g., `/calculate`, `/roll`).
  - JSON request/response contract (to be documented with OpenAPI).
- **Infrastructure & Tooling**:
  - Docker & Docker Compose for local environment.
  - PostgreSQL container for persistence.
  - VS Code recommended for IDE; optional plugins: Windsurf (AI code completions), Cursor.
  - Optional OpenAPI/Swagger for API contract documentation.

## 6. Non-Functional Requirements

- **Performance**: Frontend bundle size < 200KB gzip; dashboard load time < 2s on 3G; API proxy latency < 200ms.
- **Security**:
  - HTTPS for all communications.
  - OWASP Top 10 considerations (input validation, sanitization, CSRF protection).
  - Secure storage of session tokens and environment variables.
- **Scalability**: Stateless Next.js API routes allow horizontal scaling; PostgreSQL and Golang services can be scaled separately.
- **Availability**: Aim for 99.9% uptime (monitored in later phases).
- **Accessibility & Usability**: WCAG 2.1 AA compliance; keyboard navigation; visible focus states; color contrast in both themes.

## 7. Constraints & Assumptions

- The Golang MCP service is already implemented and reachable over HTTP at a known base URL (configurable via environment variable).
- Better Auth service account and credentials are available.
- Docker Desktop or equivalent is installed for local development.
- Developers have Node.js v20+ and Go installed locally or in containers.
- No other microservices are integrated in version 1.0—focus is on a single MCP service.

## 8. Known Issues & Potential Pitfalls

- **CORS/Networking**: The Next.js API proxy must handle CORS correctly if the Golang service listens on a different host or port. Mitigate by using internal Docker network names.
- **API Rate Limits**: If the Golang MCP service has request limits, implement exponential backoff or client-side throttling.
- **Error Propagation**: Ensure that errors from Golang (e.g., syntax errors in expressions) are caught and returned with meaningful messages, not HTTP 500.
- **Environment Configuration**: Misconfigured `.env` variables can break service URLs or database connections. Provide a sample `.env.example` and clear README instructions.
- **Schema Migrations**: If extending the user database for history logging, manage migrations with Drizzle’s migration CLI to avoid schema drift.

---

This PRD provides a clear blueprint for the AI model (and future developers) to implement the full-stack interface, from authentication to API proxying and rich UI interactions, without any guesswork. You can now generate the subsequent Technical Stack Document, Frontend Guidelines, Backend Structure, and App Flow diagrams based on this single source of truth.