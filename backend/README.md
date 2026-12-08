# Ifesquare API

The Go service powers Ifesquare's self-serve retailer ledger. It serves JSON under `/api`, authenticates with JWT cookies, and can serve the built frontend when `STATIC_DIR` points to `frontend/dist`.

## Local start

```bash
JWT_SECRET=local-development-secret go run ./cmd/server
```

Defaults: port `8080` and local SQLite database `./ifesquare.db`. Set `TURSO_DATABASE_URL` and `TURSO_AUTH_TOKEN` to use libSQL in production.

## Core behavior

- `POST /api/auth/register` creates an owner account and signs it in.
- Owners manage products, staff, settings, historical records, analytics, and day closing.
- Staff can update receipts and closing counts for the current ledger only. Price and revenue data are withheld from their API responses.
- The business date uses `Africa/Lagos` with a 2:00 AM rollover.
- Closing a day is an atomic transaction: empty closings become `opening + receipts`, master stock is updated, the day is locked, caches are invalidated, and configured notifications are dispatched.
- The auto-close worker checks after the rollover and closes unfinished prior days.

## API groups

| Group | Main endpoints |
| --- | --- |
| Health | `GET /api/health` |
| Authentication | `POST /api/auth/register`, `/login`, `/logout`; `GET/PATCH /api/auth/me` |
| Products | `GET/POST /api/products`, `PATCH/DELETE /api/products/{id}`, CSV import/template, archive and restore operations |
| Ledger | `GET /api/ledger/today`, `PATCH /api/ledger/today/{productId}`, `POST /api/ledger/close`, summary delivery |
| History and analytics | History listing, day detail/export, and monthly comparison |
| Ledger Investigator | Owner-only `POST /api/investigator/analyze` for read-only closed-day evidence and optional AI explanations |
| Owner administration | Staff accounts and audit log |

## Ledger Investigator configuration

The investigator computes findings in Go and returns them even when AI is unavailable. To enable the initial Groq provider, set `GROQ_API_KEY` in the backend environment. Optional settings are `INVESTIGATOR_AI_PROVIDER=groq`, `GROQ_MODEL` (defaults to `openai/gpt-oss-120b`), and `GROQ_BASE_URL` (defaults to Groq's OpenAI-compatible chat-completions URL). Gemini can be selected later with `INVESTIGATOR_AI_PROVIDER=gemini`, `GEMINI_API_KEY`, and optional `GEMINI_MODEL` or `GEMINI_BASE_URL`.

Provider keys are read only by the backend. The model can select only approved hypothesis and next-check categories; backend-owned templates render the wording. The API distinguishes configured, contacted, and valid-result states, limits each owner to five analyses per minute, and falls back to deterministic findings on provider timeout or error. The analysis includes only explicitly closed days and always discloses that closing-count provenance is not stored; inferred stock reduction is not necessarily sales. Gemini configuration is an adapter path only; successful Gemini connectivity has not been verified.

Each request considers at most the most recent 365 closed business days and reports findings for the latest 30 of those days; earlier included days supply historical baselines and continuity context. The loader also caps complete product-day observations at 200,000, trimming only older whole days. `analysis_window` reports available and included days/observations, the findings date range, truncation, and the hard observation limit. If the latest closed day alone exceeds the limit, the response reports that no complete-day findings were computed instead of returning partial-day results. These bounds keep recent investigation cost predictable while preserving the seven-valid-prior-observation threshold; stores with unusually large catalogs may receive a shorter history window or an explicit limit result.

## Data and operations

SQLite development and Turso production use the same 11 embedded migrations in `internal/db/migrations/`. Mutations invalidate related in-memory cache entries. Optional services include Termii SMS, SMTP email, and Sentry; each activates only when its environment variables are present.

## Verification

```bash
go test ./...
go build -o bin/server ./cmd/server
```
