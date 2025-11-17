# Tech Stack Document for mcp-golang-expression-roller

This document explains, in easy-to-understand terms, why each technology was chosen for the mcp-golang-expression-roller project and how they work together to create a fast, secure, and user-friendly application.

## 1. Frontend Technologies

Our frontend is the part of the application that runs in the user’s browser. It handles everything you see and interact with.

- **Next.js 15 (App Router)**
  • A React-based framework that makes page routing and data fetching straightforward.  
  • Handles both static and server-rendered pages, improving load times and SEO.  
  • Built-in support for API routes lets us create secure server endpoints alongside the UI.

- **React**  
  • The core library for building interactive user interfaces.  
  • Breaks the UI into reusable components (buttons, forms, tables), making development faster and maintenance easier.

- **TypeScript**  
  • Adds strong typing to JavaScript, catching errors early and improving overall code quality.  
  • Helps define clear contracts for data passed between components and to the backend.

- **Tailwind CSS v4**  
  • A utility-first CSS framework that provides small, composable classes (e.g., `p-4`, `text-center`) to style elements.  
  • Speeds up styling by avoiding writing custom CSS from scratch.

- **shadcn/ui**  
  • A collection of pre-built, accessible UI components (inputs, buttons, cards, tables) that work seamlessly with Tailwind.  
  • Ensures a consistent look and feel across the application without building every component by hand.

- **next-themes**  
  • Enables light/dark mode theming with minimal setup.  
  • Lets users switch between themes instantly, improving usability in different lighting conditions.

## 2. Backend Technologies

The backend handles data operations, user authentication, and acts as a secure bridge to our Golang MCP service.

- **Next.js API Routes (Serverless Functions)**  
  • Let us define custom endpoints within the same codebase as the frontend.  
  • Act as a “Backend for Frontend” (BFF), hiding the Golang service URL from the browser and centralizing business logic.

- **Better Auth**  
  • Provides secure user authentication (sign-in, registration, password reset) out of the box.  
  • Manages user sessions and protects API routes, so only authorized users can access the dashboard and tools.

- **Drizzle ORM**  
  • A TypeScript-friendly library for interacting with PostgreSQL in a type-safe way.  
  • Ensures database queries match our code’s data types, reducing runtime errors.

- **PostgreSQL**  
  • A reliable, open-source relational database.  
  • Stores user profiles, preferences, and optional histories of calculations or dice rolls.

## 3. Infrastructure and Deployment

These tools and patterns ensure the app is easy to set up, reliable to run, and straightforward to update.

- **Docker & Docker Compose**  
  • Containerize the frontend, database, and eventually the Golang MCP service into isolated environments.  
  • A single `docker-compose up` command spins up the entire stack locally, ensuring everyone on the team runs the same setup.

- **Version Control (Git + GitHub)**  
  • Tracks code changes, enables collaboration, and maintains a history of who changed what and when.  
  • Supports pull requests and code reviews to keep quality high.

- **CI/CD Pipeline (e.g., GitHub Actions)**
  • Automates testing, linting, and deployment whenever code is pushed.  
  • Catches errors early and speeds up the release of new features or bug fixes.

- **Environment Variables**  
  • Store service URLs, database credentials, and secret keys outside the codebase.  
  • Makes it simple to switch between development, staging, and production settings.

## 4. Third-Party Integrations

We rely on external services to handle specialized tasks, speeding up development and improving reliability.

- **Better Auth** (Authentication Service)  
  • Offloads secure login and session management to a trusted provider.  
  • Reduces the risk of security vulnerabilities in our own code.

*(No payment or analytics tools are currently integrated, but the setup can easily be extended to include services like Stripe or Google Analytics in the future.)*

## 5. Security and Performance Considerations

We’ve built in measures to protect user data and deliver a smooth experience.

- **Authentication & Authorization**  
  • All protected pages and API routes verify that a user is signed in before granting access.  
  • Session cookies or tokens are securely stored and transmitted over HTTPS.

- **Data Protection**  
  • Sensitive secrets (API keys, database passwords) are never checked into the code repository.  
  • Database access is restricted by role and network rules within Docker or the hosting platform.

- **Performance Optimizations**  
  • Server-Side Rendering (SSR) and static generation reduce initial load times and improve SEO.  
  • Tailwind’s utility classes generate small, optimized CSS bundles.  
  • Code splitting and lazy loading ensure users only download the code they need for each page.

## 6. Conclusion and Overall Tech Stack Summary

The mcp-golang-expression-roller starter combines a modern, type-safe frontend with a secure, easy-to-manage backend and a one-command local development environment. Key benefits:

- **Rapid UI Development:** Pre-built components (`shadcn/ui` + Tailwind) and TypeScript typing make building features quick and reliable.  
- **Secure User Management:** Better Auth handles all authentication flows, letting you focus on core application logic.  
- **BFF Pattern:** Next.js API routes keep service URLs private and centralize error handling and request validation.  
- **Unified Dev Environment:** Docker Compose ensures every team member works with the same setup, reducing onboarding time and “it works on my machine” issues.

Together, these choices provide a solid foundation for building a user-facing interface to your Golang MCP service. You can now focus on implementing your calculator and dice-rolling logic, confident that the authentication, UI, and infrastructure are already in place.