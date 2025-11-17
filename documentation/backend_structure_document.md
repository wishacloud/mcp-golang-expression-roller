# Backend Structure Document

## 1. Backend Architecture

This project uses a **Backend-for-Frontend (BFF)** pattern where the Next.js application acts as a secure middle layer between the user interface and one or more backend microservices written in Go. The main design goals are scalability, maintainability, and performance:

- Next.js (App Router) handles routing, server-side logic, and API route handlers.  
- Drizzle ORM provides type-safe database interactions with PostgreSQL.  
- Better Auth manages user authentication and session handling.  
- A standalone Golang microservice (the MCP service) exposes HTTP endpoints for expression calculation and dice rolling.  
- Docker Compose ties together the frontend, database, and Go service into a single local development environment.

How this supports our goals:

- **Scalability:** Each component (Next.js, database, Go service) runs in its own container or instance. You can scale them independently in production (e.g., more Next.js replicas behind a load balancer).  
- **Maintainability:** Code is separated by responsibility—UI logic lives in React/Next.js, business logic lives in Go microservices, data layer in the ORM. Clear folder structure keeps components organized.  
- **Performance:** Server-side rendering and API route handlers in Next.js reduce round trips. Drizzle ORM’s connection pooling optimizes database access. Docker containers ensure consistent performance across environments.

## 2. Database Management

We use PostgreSQL as our primary data store. Key points:

- Database Type: Relational (SQL)  
- Management Library: Drizzle ORM (TypeScript-based)  
- Data storage: Docker container for local development, managed service (e.g., AWS RDS) in production  

Data is organized into tables for users, sessions, and optional calculation history. Drizzle ORM generates type-safe queries and migrations, ensuring our code matches the database schema exactly. Connection pooling and environment-based credentials help maintain performance and security.

## 3. Database Schema

Below is a human-readable overview and the corresponding SQL schema for PostgreSQL.

### Human-Readable Overview

- **users**: Stores registered user profiles (ID, email, hashed password, creation date).  
- **sessions**: Tracks active login sessions (session token, user ID, expiration).  
- **calculations** (optional): Records each expression calculation or dice roll made by a user (user ID, input, result, timestamp).  

### SQL Schema (PostgreSQL)

```sql
-- users table
type: TABLE
columns:
  - id: SERIAL PRIMARY KEY
  - email: VARCHAR(255) UNIQUE NOT NULL
  - password_hash: TEXT NOT NULL
  - created_at: TIMESTAMP WITH TIME ZONE DEFAULT now()

-- sessions table
type: TABLE
columns:
  - token: TEXT PRIMARY KEY
  - user_id: INTEGER REFERENCES users(id) ON DELETE CASCADE
  - expires_at: TIMESTAMP WITH TIME ZONE NOT NULL

-- calculations table (optional)
type: TABLE
columns:
  - id: SERIAL PRIMARY KEY
  - user_id: INTEGER REFERENCES users(id) ON DELETE SET NULL
  - input_text: TEXT NOT NULL
  - result_text: TEXT NOT NULL
  - created_at: TIMESTAMP WITH TIME ZONE DEFAULT now()
```

## 4. API Design and Endpoints

We follow a RESTful style for our Next.js API routes and the Go microservice endpoints.

### Next.js (BFF) Endpoints

- **POST /api/auth/login**: Verifies credentials via Better Auth, returns session cookie.  
- **POST /api/auth/logout**: Clears user session.  
- **GET /api/user/profile**: Returns current user’s profile if authenticated.  
- **POST /api/mcp/calculate**: Receives an expression string, validates session, forwards to Go service, returns calculated result.  
- **POST /api/mcp/roll**: Receives roll parameters (e.g., "2d6"), validates session, forwards to Go service, returns roll outcome.  

### Golang MCP Service Endpoints

- **POST /calculate**  
  Request: `{ expression: string }`  
  Response: `{ result: number | string }`  

- **POST /roll**  
  Request: `{ notation: string }`  
  Response: `{ rolls: [number], total: number }`  

Next.js API routes call these Go service endpoints over HTTP, then sanitize and forward the responses back to the client.

## 5. Hosting Solutions

For production, we recommend the following cloud-based setup:

- **Next.js Frontend & BFF**: Vercel or AWS (ECS/EKS) with Docker containers.  
- **PostgreSQL Database**: Managed service like AWS RDS or Google Cloud SQL for automated backups and scaling.  
- **Golang MCP Service**: Docker container deployed on AWS ECS/EKS or Google Cloud Run.  

Benefits:

- **Reliability:** Managed services offer high availability and automated failover.  
- **Scalability:** Containers can auto-scale based on load.  
- **Cost-effectiveness:** Pay-as-you-go pricing; scale down non-production environments when idle.

## 6. Infrastructure Components

- **Load Balancer:** Routes traffic to multiple Next.js instances for high availability.  
- **Reverse Proxy (e.g., Nginx or AWS ALB):** Handles TLS termination, redirects API calls to the appropriate service.  
- **Caching Layer (Redis, optional):** Stores frequent API responses or session data to reduce load on the database.  
- **Content Delivery Network (CDN):** Serves static assets (JS, CSS, images) to users from edge locations for faster load times.  
- **Docker Compose (development):** Orchestrates frontend, PostgreSQL, and Go service locally with a single command.

Together, these components ensure fast, reliable delivery of both dynamic API responses and static frontend assets.

## 7. Security Measures

- **Authentication:** Better Auth handles secure login, registration, and session cookies.  
- **Authorization:** Route handlers check user sessions before processing sensitive API calls.  
- **Data Encryption:** HTTPS/TLS for all client–server and server–server communication.  
- **Environment Variables:** Secrets (DB credentials, API keys) are never checked into source code.  
- **Database Security:** Use least-privilege database roles; enable encryption at rest in managed DB.  
- **OWASP Best Practices:** Input validation, output encoding, helmet headers, and secure cookie flags.

## 8. Monitoring and Maintenance

- **Application Monitoring:** Prometheus and Grafana for collecting metrics (request latency, error rates).  
- **Log Aggregation:** ELK stack (Elasticsearch, Logstash, Kibana) or a SaaS solution like Datadog/Cloudwatch.  
- **Health Checks:** Regular HTTP health endpoints for Next.js and Go services; auto-restart on failure.  
- **Database Backups & Migrations:** Automated nightly backups; Drizzle ORM migration scripts run on deploy.  
- **CI/CD Pipeline:** GitHub Actions (or similar) runs linting, tests, builds Docker images, and deploys to staging/production.

## 9. Conclusion and Overall Backend Summary

This backend structure uses a clear separation of concerns: a Next.js BFF layer for authentication and API routing, a PostgreSQL database managed via Drizzle ORM, and a dedicated Golang microservice for core MCP logic. Docker Compose simplifies local development, while cloud-based containers and managed services ensure production reliability and scalability. Security, monitoring, and maintenance are built into the design, ensuring the application remains robust and easy to operate as it grows. This setup aligns with modern best practices and provides a solid foundation for expanding your expression calculator, dice roller, or any future microservices.