# Frontend Guideline Document

## 1. Frontend Architecture

**Overview**  
Our frontend is built on Next.js 15 using the App Router, React, and TypeScript. It follows the Backend-for-Frontend (BFF) pattern, meaning Next.js not only serves pages but also hosts API Route Handlers that act as a secure proxy to our backend Golang MCP service.

**Key Technologies**  
- Next.js 15 (App Router) for server-side rendering, static generation, and API routes  
- React (functional components, hooks)  
- TypeScript for type safety  
- Tailwind CSS v4 + `shadcn/ui` for styling and pre-built components  
- `next-themes` for light/dark mode  
- Better Auth for authentication  
- Drizzle ORM + PostgreSQL for user data  
- Docker & Docker Compose for local development

**Scalability & Maintainability**  
- **Component-based structure:** Clear separation of UI pieces.  
- **BFF layer:** Centralizes authentication and external API calls, so client code stays thin.  
- **TypeScript:** Early error detection and clear data contracts.  
- **Modular folders:** `app/`, `components/`, `lib/`, `db/` keep logic organized.

**Performance**  
Built-in Next.js code splitting, automatic image optimization, and server-side route handlers keep bundles small and load times fast.

---

## 2. Design Principles

1. **Usability**  
   - Consistent component patterns (forms, buttons, tables).  
   - Clear feedback on actions (loading spinners, success/error states).  

2. **Accessibility**  
   - Semantic HTML, ARIA attributes where needed.  
   - Keyboard navigation and focus management.  
   - Contrast ratios matching WCAG guidelines.

3. **Responsiveness**  
   - Mobile-first using Tailwind’s responsive utilities.  
   - Flexbox and CSS Grid for layouts that adapt to screen size.

4. **Security**  
   - All user interactions requiring data go through server-side Route Handlers.  
   - No secrets or service URLs are exposed to the client.

---

## 3. Styling and Theming

**Approach**  
- Utility-first CSS with Tailwind CSS.  
- Pre-built, accessible components from `shadcn/ui` for inputs, buttons, cards, tables.

**Methodology**  
- No external CSS files or BEM.  
- Styles composed via Tailwind classes.  
- Customizations via Tailwind configuration and CSS variables.

**Theming**  
- Implemented via `next-themes`.  
- Theme state stored in localStorage.  
- CSS variables define colors in both light and dark modes.

**Visual Style**  
- Modern, flat design with subtle glassmorphism on cards (semi-opaque backgrounds with slight blur).  
- Consistent spacing and rounded corners.

**Color Palette**  
| Name       | CSS Variable | Hex     | Usage                           |
|------------|--------------|---------|---------------------------------|
| Primary    | `--color-primary`   | #3B82F6 | Links, primary buttons          |
| Secondary  | `--color-secondary` | #10B981 | Accent elements, success states |
| Danger     | `--color-danger`    | #EF4444 | Error messages, destructive     |
| Background | `--color-bg`        | #F3F4F6 | Page background (light mode)    |
| Surface    | `--color-surface`   | #FFFFFF | Cards, modals (light mode)      |
| Text Main  | `--color-text`      | #111827 | Primary text                    |
| Dark BG    | `--color-bg-dark`   | #1F2937 | Page background (dark mode)     |
| Dark Surface | `--color-surface-dark` | #111827 | Cards, modals (dark mode)  |

**Fonts**  
- Primary font: `Inter, system-ui, sans-serif`  
- Fallback: system UI fonts for performance and familiarity.

---

## 4. Component Structure

**Organization**  
- `components/ui/`: Reusable building blocks (`Button.tsx`, `Input.tsx`, `Card.tsx`, `Table.tsx`).  
- `components/auth-buttons.tsx`: Sign-in/out controls.  
- `app/`: Page components and layouts.  
- `app/api/`: Route Handlers for all backend interactions.

**Reusability & Maintainability**  
- Atomic components with clear props for maximum reuse.  
- Styles and behavior encapsulated within each component.  
- New MCP tools simply import existing UI pieces and supply props.

---

## 5. State Management

**Local Component State**  
- `useState`, `useEffect` for form fields, loading flags, and simple UI toggles.

**Global/Multi-Component State**  
- Recommended: Zustand or Jotai for lightweight, flexible stores.  
- Example: a store to hold the latest calculation result or dice roll, loading state, and errors.

**Session State**  
- Better Auth exposes a React hook (`useSession`) to guard protected pages and pass session data to Route Handlers.

---

## 6. Routing and Navigation

**Page Routing**  
- Next.js App Router (`app/`): file-based routing, nested layouts.  
- Example: `/app/dashboard/page.tsx` renders the protected dashboard.

**API Routes**  
- Located in `app/api/mcp/.../route.ts`.  
- Use Route Handlers to proxy calls to the Golang microservice.  

**Navigation Structure**  
- Top nav or side nav component linking to different MCP tools.  
- Guarded by authentication; users are redirected to sign-in if not logged in.

---

## 7. Performance Optimization

1. **Code Splitting & Lazy Loading**  
   - Next.js automatically splits pages.  
   - Use `next/dynamic` to lazy-load heavy components (e.g., charts).

2. **Asset Optimization**  
   - `next/image` for responsive, optimized images.  
   - SVG icons via `@svgr/webpack` for minimal bundle size.

3. **Caching**  
   - Route Handlers leverage in-memory caching or edge caching where appropriate.  
   - HTTP caching headers set for static assets.

4. **CSS Size**  
   - Purge unused Tailwind classes in production via `content` paths in `tailwind.config.js`.

---

## 8. Testing and Quality Assurance

**Linting & Formatting**  
- ESLint with TypeScript plugins.  
- Prettier for code formatting.  

**Unit Tests**  
- Jest + React Testing Library for component logic and rendering.  
- Focus on form validation, state updates, and error states.

**Integration Tests**  
- Test Next.js Route Handlers directly using Supertest or Next’s built-in test utilities.

**End-to-End (E2E) Tests**  
- Cypress or Playwright for user flows: sign in, navigate to dashboard, calculate expression, display result.

**Continuous Integration**  
- GitHub Actions pipeline to run lint, type-check, unit tests, and E2E tests on each PR.

---

## 9. Conclusion and Overall Frontend Summary

This guideline lays out a clear, modern frontend architecture centered on Next.js, React, and TypeScript. By embracing a component-based approach, utility-first styling with Tailwind CSS, and a BFF pattern that leverages Next.js Route Handlers, we ensure the application is scalable, maintainable, and secure. Design principles—usability, accessibility, and responsiveness—guide every decision, while theming and a defined color palette maintain visual consistency. State management is intentionally lightweight, and performance optimizations keep the user experience snappy. Finally, our comprehensive testing strategy ensures that both UI components and API integrations remain reliable as the codebase grows. Together, these guidelines empower any developer—novice or expert—to build, extend, and maintain a robust user interface for your Golang MCP service without confusion or ambiguity.