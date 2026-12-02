# AGENTS.md

Multi-tenant website builder for psychologists/clinics: Go (Chi, pgx, sqlc) Modular Monolith + PostgreSQL (RLS) + Astro SSR (`pnpm` monorepo).

## Non-Negotiable Rules
1. **Tenant & RLS:** Derive `tenant_id` only from verified Host (public site) or authenticated membership (admin/buyer)—never from client body/query/header. Access tenant data only via `Store.WithTenantTx`; keep `ENABLE` and `FORCE ROW LEVEL SECURITY` and cross-tenant isolation tests (`app_user` cannot see/modify another tenant).
2. **Money & Purchases:** Store/transmit integer rials (`bigint`/`int64`, never float); display toman. Compute prices, workshop capacity, booking slots, and refunds on the backend. Snapshot purchase details in `purchases`. Keep payment `Verify` idempotent.
3. **Cache & Outbox:** Return `Cache-Control: private, no-store` for admin, account, tracking, and `/preview` routes. Public cache keys include Host + path. Record cache-invalidation Outbox events inside the **same DB transaction** as data mutations; never purge CDN directly from handlers.
4. **SQL & Migrations:** Use parameterized `sqlc` queries only (no string concatenation). Never edit applied migrations; add a new migration with both `up` and `down`.
5. **Templates & Uploads:** Never execute arbitrary customer JS/Astro; use only approved versioned templates in the registry. Validate upload MIME/magic bytes and size limits.
6. **Errors & Scope:** Never swallow errors (`catch`/`if err`). Do not weaken tests, lint, or RLS to make checks pass. Make only task-scoped changes.

## Ask Before Changing
- Adding Go/npm dependencies (outside `docs/patterns/README.md`), Redis, Kubernetes, microservices, or external queues.
- Altering `docs/psychology/DECISIONS.md`, DB schema/RLS, auth/roles, payment/money rules, domain/SSL handling, public caching, or touching `>5` files / resolving contradictory docs.
- Running `git push`, `merge`, DNS changes, or production deploys.

## Workflow & Verification
- Read only task-relevant files (`IMPLEMENTATION_ROADMAP.md`, `docs/psychology/TASKS.md`, `## وضعیت فعلی` of `docs/psychology/PROGRESS.md`, `docs/psychology/DECISIONS.md`, `docs/patterns/`).
- Do not invent library APIs; check local source/`node_modules`/`go doc`.
- After edits, run `make verify-psychology` and `pnpm lint` (plus `make test-db` for DB/RLS/query changes) and report exact observed outcomes.
