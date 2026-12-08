# Ledger Testing with Postman

> **Safety:** The legacy Postman walkthrough below is not an investigator staging procedure. Do not use it to set up this feature. It references an obsolete seed flag and example records. Use the isolated investigator procedure below, which uses a fresh SQLite database under `/tmp`, synthetic accounts only, and disables AI providers.

## Isolated AI Ledger Investigator staging

This procedure runs the real server, authentication middleware, mounted investigator route, SQLite migrations, analysis query, and deterministic analysis against synthetic records. It does not read repository `.env` files at server start, connect to Turso, use merchant data, or contact an AI provider. It leaves the temporary database under `/tmp` for review; do not point it at any existing database.

### 1. Create an isolated server and database

Run from the repository root. The server binary is built from source, then launched with a temporary working directory so `godotenv.Load()` cannot find the repository's backend `.env`. The database path is explicit and must remain inside this new temporary directory.

```bash
set -eu
STAGE_ROOT="$(mktemp -d /tmp/ifesquare-investigator-stage.XXXXXX)"
STAGE_PORT=18080
chmod 700 "$STAGE_ROOT"
mkdir -m 700 "$STAGE_ROOT/empty-env"
printf 'Temporary staging directory: %s\n' "$STAGE_ROOT"
(cd backend && go build -o "$STAGE_ROOT/ifesquare-server" ./cmd/server)
```

In a dedicated terminal, start the server. These values are staging-only overrides; leave the provider disabled and do not add API keys.

```bash
cd "$STAGE_ROOT"
env DB_PATH="$STAGE_ROOT/staging.sqlite" \
  TURSO_DATABASE_URL= TURSO_AUTH_TOKEN= \
  JWT_SECRET=local-investigator-staging-only-signing-key \
  APP_ENV=development SENTRY_DSN= INVESTIGATOR_AI_PROVIDER=disabled \
  PORT="$STAGE_PORT" ./ifesquare-server
```

Confirm only that the health endpoint responds; it should report the local business date and timezone. Stop this exact server with Ctrl-C after the procedure. Do not start the server from `backend/` or set a Turso URL.

### 2. Create only synthetic accounts

Use a second terminal from the repository root. Enter one temporary password when prompted; it is not saved in the repository or environment files. Register both owners through the real public registration route, then create owner A's staff account through the owner-only user API. The cookie jars contain local JWTs; keep them inside the mode-700 temporary directory and do not print their contents.

```bash
read -rsp 'Temporary password for synthetic accounts: ' STAGE_PASSWORD
printf '\n'
export STAGE_PASSWORD
# In this terminal, set STAGE_ROOT to the exact path printed by step 1.
STAGE_ROOT=/tmp/ifesquare-investigator-stage.REPLACE_WITH_PRINTED_SUFFIX
register_owner() {
  email="$1"
  curl --silent --show-error --fail-with-body \
    --cookie-jar "$STAGE_ROOT/${email%%@*}.cookies" \
    -o "$STAGE_ROOT/${email%%@*}-register.json" \
    -H 'Content-Type: application/json' \
    --data-binary "$(python3 -c 'import json,os,sys; print(json.dumps({"email":sys.argv[1],"password":os.environ["STAGE_PASSWORD"],"store_name":"Synthetic Investigator Stage","phone_number":""}))' "$email")" \
    "http://localhost:$STAGE_PORT/api/auth/register"
}
register_owner investigator-owner-a@example.invalid
register_owner investigator-owner-b@example.invalid
curl --silent --show-error --fail-with-body \
  --cookie "$STAGE_ROOT/investigator-owner-a.cookies" \
  -H 'Content-Type: application/json' \
  --data-binary "$(python3 -c 'import json,os; print(json.dumps({"email":"investigator-staff-a@example.invalid","password":os.environ["STAGE_PASSWORD"]}))')" \
  -o "$STAGE_ROOT/investigator-staff-a-create.json" \
  "http://localhost:$STAGE_PORT/api/users"
# Sign the staff account in so its own cookie jar exists for the RBAC check.
curl --silent --show-error --fail-with-body \
  --cookie-jar "$STAGE_ROOT/investigator-staff-a.cookies" \
  -H 'Content-Type: application/json' \
  --data-binary "$(python3 -c 'import json,os; print(json.dumps({"email":"investigator-staff-a@example.invalid","password":os.environ["STAGE_PASSWORD"]}))')" \
  -o "$STAGE_ROOT/investigator-staff-a-login.json" \
  "http://localhost:$STAGE_PORT/api/auth/login"
unset STAGE_PASSWORD
```

The fixture loader refuses databases outside `/tmp/ifesquare-investigator-stage.*`, symlinked paths, any database with users other than these three synthetic accounts, incorrect owner/staff roles, or existing ledger rows for these accounts. It opens SQLite in read/write-existing mode and refuses to create a database. It inserts no users or schema and refuses to overwrite prior fixture rows.

### 3. Seed and inspect the synthetic scenarios

From the repository root, use the database created by the server above:

```bash
python3 scripts/seed-investigator-staging.py --database "$STAGE_ROOT/staging.sqlite"
```

The seed creates 400 explicitly closed synthetic dates for owner A, 550 load-test products per date, ten scenario products, and a separate owner B with eight dates and one product. It uses only synthetic products and ledger rows; the 550-product load drives the real 200,000-observation cap. No prices are returned by the investigator endpoint. Scenario product names are prefixed `STAGE` for identification.

Scenarios include stable movement; a final reduction above seven valid prior observations; a receipt outlier after seven valid prior observations; consecutive-day opening mismatch; a missing product-day record; insufficient history; negative opening; negative receipts; a missing closing quantity; and an archived product with a missing product day so its continuity finding carries the archive limitation. Owner B has separate rows, including its own anomalous final reduction, so response isolation can be checked positively. The fixture's history exceeds both the 365-day context limit and 200,000-observation limit; the response must explicitly disclose truncation and included ranges.

### 4. Exercise the mounted API without provider access

Owner A's single response contains the seeded deterministic scenarios. Save it to the temporary directory rather than printing the full response or cookie. A Python check can inspect that response locally; for example:

```bash
STAGE_PORT=18080
curl --silent --show-error --fail-with-body \
  --cookie "$STAGE_ROOT/investigator-owner-a.cookies" \
  -X POST "http://localhost:$STAGE_PORT/api/investigator/analyze" \
  -o "$STAGE_ROOT/owner-a-analysis.json"
python3 - "$STAGE_ROOT/owner-a-analysis.json" <<'PY'
import json, sys
data = json.load(open(sys.argv[1], encoding="utf-8"))
print(json.dumps({
    "closed_days": data["closed_days"],
    "analysis_window": data["analysis_window"],
    "ai_provider_configured": data["ai_provider_configured"],
    "ai_provider_contacted": data["ai_provider_contacted"],
    "ai_explanation_status": data["ai_explanation_status"],
    "findings": [{"type": f["type"], "date": f["date"], "product": f["product"], "evidence": f["evidence"]} for f in data["findings"]],
}, indent=2))
PY
```

Expected: owner A receives only owner A products and dates; analysis window reports truncation with available versus included dates/observations; findings include the high reduction, unusual receipts, opening mismatch, gap-unavailable continuity, insufficient history, invalid negative quantities, missing closing, and the archived-product continuity limitation. The provider fields must be `false`, `false`, and `not_configured`. Reduction is inferred arithmetic, not verified sales. The exact finding count can vary if the algorithm is intentionally updated, so verify types, named synthetic products, dates, raw figures, and limitations rather than snapshotting a large response.

Check owner B, staff, and anonymous access using the same mounted route:

```bash
curl --silent --show-error --fail-with-body \
  --cookie "$STAGE_ROOT/investigator-owner-b.cookies" \
  -X POST "http://localhost:$STAGE_PORT/api/investigator/analyze" \
  -o "$STAGE_ROOT/owner-b-analysis.json"
curl --silent --show-error -o "$STAGE_ROOT/staff-response.json" \
  -w 'staff HTTP %{http_code}\n' \
  --cookie "$STAGE_ROOT/investigator-staff-a.cookies" \
  -X POST "http://localhost:$STAGE_PORT/api/investigator/analyze"
curl --silent --show-error -o "$STAGE_ROOT/anonymous-response.json" \
  -w 'anonymous HTTP %{http_code}\n' \
  -X POST "http://localhost:$STAGE_PORT/api/investigator/analyze"
```

Expected: staff returns 403 even though authentication middleware resolves the staff scope to owner A; anonymous returns 401. Owner B's findings must contain no owner A product IDs/names, and its own response should contain only `OWNER-B-ONLY Synthetic Item` with an unusual-reduction finding. Do not use the frontend's `/api/users` response as proof of investigator access control; these calls target the actual mounted endpoint.

The server limiter allows five requests per owner per rolling minute and returns HTTP 429 plus `Retry-After: 60` on the sixth. The response and cookie files stay in the temporary directory; do not include cookies or JWTs in reports.

### 5. Optional local dashboard check (provider remains disabled)

The investigator card is mounted in the owner dashboard and calls the read-only endpoint directly, without the offline mutation queue. Start Vite with a generated staging config that uses the project config, loads no repository `.env*` files, and proxies `/api` to the staging server so cookie auth stays same-origin. Run from the repository root in another terminal:

```bash
STAGE_PORT=18080
cd "$(git rev-parse --show-toplevel)"
cat > "$STAGE_ROOT/vite.stage.config.mjs" <<EOF
import base from "$PWD/frontend/vite.config.ts"
export default {
  ...base,
  envDir: "$STAGE_ROOT/empty-env",
  server: {
    ...(base.server || {}),
    host: "localhost",
    port: 5173,
    strictPort: true,
    proxy: {
      ...((base.server && base.server.proxy) || {}),
      "/api": { target: "http://localhost:$STAGE_PORT", changeOrigin: true },
    },
  },
}
EOF
cd frontend
VITE_API_URL= npx vite --config "$STAGE_ROOT/vite.stage.config.mjs"
```

Open `http://localhost:5173`, sign in with one synthetic owner account, and use **Analyse closed days**. Confirm loading, deterministic findings, evidence and truncation. Sign out and sign in as the synthetic staff member; the card must not appear. To check the empty state, use a separate fresh staging directory/database with only a synthetic owner and no ledger days; do not delete/reinitialize the seeded fixture. For the error state, stop the local server and retry the card. Restore the server and verify the result state. No external provider call is made in this procedure.

### Evidence boundary and limitations

- **Specification:** `docs/full_feature_specification.md` and canonical Notion Investigator documents state intended behavior.
- **Source/tests:** `backend/internal/investigator` and `backend/cmd/server/investigator_route_test.go` establish deterministic algorithms, handler and route checks, and provider-disabled behavior in automated tests.
- **Runtime:** Only a run against the isolated temporary SQLite DB with this procedure establishes local HTTP/auth/UI behavior. It is not evidence of staging deployment, production database isolation, or live Groq connectivity.
- **Provider:** Keep `INVESTIGATOR_AI_PROVIDER=disabled`; do not add Groq/Gemini keys or make provider calls during this preparation. Before the first live Groq request, obtain review approval, confirm the staging owner/data scope, configure the backend secret through the approved staging secret manager, and run a controlled request with a synthetic finding only.

## Prerequisites

1. Start the server:
   ```bash
   cd backend
   JWT_SECRET=changeme go run ./cmd/server
   ```

2. Seed an admin user (one time):
   ```bash
   JWT_SECRET=changeme ADMIN_EMAIL=admin@test.com ADMIN_PASSWORD=test123 go run ./cmd/server -seed
   ```

3. Open Postman.

---

## Step 1 — Login to get the cookie

**Request**

```
POST http://localhost:8080/api/auth/login
```

**Body** (raw JSON):
```json
{
  "email": "admin@test.com",
  "password": "test123"
}
```

**After sending:** Postman will automatically store the `token` httpOnly cookie (go to **Cookies** in the response headers section to confirm).

---

## Step 2 — Create some products

**Request**

```
POST http://localhost:8080/api/products
```

**Body** (raw JSON):
```json
{
  "name": "Coca-Cola",
  "unit": "bottle",
  "price": 3000,
  "stock": 50
}
```

Create 2–3 more products to have data to work with:
```json
{ "name": "Water",     "unit": "bottle", "price": 1500, "stock": 100 }
{ "name": "Chips",     "unit": "pack",   "price": 5000, "stock": 30  }
```

---

## Step 3 — View today's ledger (auto-creates entries)

**Request**

```
GET http://localhost:8080/api/ledger/today
```

**Expected response** — an array of entries, one per product, each with:

```json
{
  "id": 1,
  "day_date": "2026-07-12",
  "product_id": 1,
  "opening": 50,
  "receipts": 0,
  "closing": null,
  "price": 3000,
  "product_name": "Coca-Cola",
  "product_unit": "bottle"
}
```

Note that `opening` matches the product's current `stock` at the time the entry was created, and `closing` is `null`.

---

## Step 4 — Add receipts and manual closing counts

Simulate a day of business:

**Request**

```
PATCH http://localhost:8080/api/ledger/today/1
```

**Body**:
```json
{
  "receipts": 10,
  "closing": 55
}
```

This means:
- You had 50 bottles at opening
- Received 10 more (receipts)
- Counted 55 at closing (5 were sold / used)

Repeat for other products:
```
PATCH http://localhost:8080/api/ledger/today/2   → { "receipts": 5,  "closing": 90  }
PATCH http://localhost:8080/api/ledger/today/3   → { "receipts": 20, "closing": 40  }
```

You can also update just `receipts` or just `closing` individually.

**Verify** by calling `GET /api/ledger/today` again.

---

## Step 5 — Close the day

**Request**

```
POST http://localhost:8080/api/ledger/close
```

**Expected:**
```json
{ "message": "day closed" }
```

What happens internally (in a single transaction):

1. Any entry where `closing IS NULL` gets `closing = opening + receipts`
2. Each product's `stock` is updated to match its `closing` count
3. The day gets a `closed_at` timestamp

---

## Step 6 — Verify the close

### Check that product stock was updated

**Request**

```
GET http://localhost:8080/api/products
```

Coca-Cola stock should now be `55`, Water `90`, Chips `40`.

### Check history

```
GET http://localhost:8080/api/history
```

Returns all closed entries across all days. Filter by date:

```
GET http://localhost:8080/api/history/2026-07-12
```

---

## Step 7 — Next day flow

The next time you call `GET /api/ledger/today`, it creates fresh entries for the new date with `opening` set to each product's current `stock`.

1. Check products to see current stock
2. `GET /api/ledger/today` — entries created with correct openings
3. Update receipts/closing during the day
4. `POST /api/ledger/close` at end of day

---

## Full flow at a glance

| Step | Action |
|---|---|
| 1 | `POST /api/auth/login` — authenticate |
| 2 | `POST /api/products` — create products |
| 3 | `GET /api/ledger/today` — opens the day, creates entry rows |
| 4 | `PATCH /api/ledger/today/:productId` — record receipts/closing |
| 5 | `POST /api/ledger/close` — finalize day, update stock |
| 6 | `GET /api/products` — confirm stock updated |
| 7 | Next day → repeat from step 3 |
