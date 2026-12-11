# Agent Rules — Ifesquare

## Shared lifecycle and IfeSquare-specific rules

Follow the global [Canonical Cross-Project Workflow — Idea to Operations](https://app.notion.com/p/427062dc049a81f48313e05898321304) and shared lifecycle skill for general process. This file preserves IfeSquare's implementation constraints, operational procedures, and code-coupled technical-log exception. Read current product requirements and decisions from the project's Notion section.

## Development Workflow: Design-Gated Implementation
User-facing work follows the global lifecycle stages, including an approved experience design before implementation. The current UI is **not** an approved design basis: it was built code-first and is treated as behaviour evidence only.

- Every visual decision follows the canonical **Design reference standard (strict)**: a real reference showing the element, foundations before components, at least ten components in the leading set, three to five references per component, and owner approval before promotion. Records live in the project's Notion Design Record.
- Do not invent colours, type, spacing, component anatomy, or screen treatment. If no reference exists, leave the decision open and ask for a capture.
- If the shared OS kit does not cover the target platform, extend the shared kit with labelled specimens before treating OS chrome as settled.

- Do not treat existing screens, components, or mobile layouts as an approved visual direction. The 2026-12-09 reset overrules the current UI.
- Before implementing a user-facing change, start from the approved product requirement, workflow, and design for that scope. If those do not exist, complete the relevant lifecycle stage first rather than coding ahead of them.
- Pencil is an optional authoring tool, not a required gate. The design approval requirement is not optional.
- Backend work that does not change user-facing experience may proceed on its approved technical scope, but it does not approve any UI.

This does not bypass global intake, product requirements, risk-based evidence, or verification when those stages matter for the task.

## Local Technical File Logging
For **every file modified or created during a task**, agents document locally:
1. Exact file path and functional purpose.
2. Technologies, libraries, and dependencies used.
3. Styling, Tailwind v4 tokens, and UI layout applied.
4. Business logic, state changes, error handling, and API contracts.
5. Invariants verified (RBAC, 2 AM rollover, offline queue, atomic transactions).

Append this breakdown to `docs/tech-logs/YYYY-MM-DD.md` for code-adjacent implementation history. Do not sync this technical log into a Linear document. Linear is reserved for implementation issues and execution status; durable product/system decisions and reusable build insights belong in Notion. If a durable decision changes, update the canonical Notion reference and link it from the relevant Linear issue.

## Agent Skills Reference
Comprehensive domain context lives in `.agents/skills/`:
- `allonifesquare`: Master entry skill, product context, invariants, and workflows.
- `ifesquare-ai-instructions`: Coding rules, safekeeping, and invariant enforcement.
- `ifesquare-tech-logging`: Specification and template for granular file logging.
- `ifesquare-feature-specification`: Full feature specification, API endpoints, and schema.
- `ifesquare-design`: Styling tokens, components, and design system.
- `ifesquare-backend`: Go backend architecture, caching, and migrations.
- `ifesquare-frontend`: React 19, Tailwind v4, PWA, and offline IndexedDB sync.
- `ifesquare-daily-logs`: Chronological implementation history from Linear.

## Notion and Linear responsibilities
Use Notion as the canonical durable home for Ifesquare product/system context, requirements, workflows, research, and decisions. Use the [Ifesquare Linear project](https://linear.app/emanncode/project/ifesquare-6b11239c548c/overview) for implementation issues, bugs, ownership, priority, status, and releases. Search for the existing Notion project page before creating or revising durable docs. Existing Linear documents are not authoritative merely because older instructions call them a source of truth.

## Core Business Invariants
1. **2:00 AM Rollover**: Business day rolls over at 2:00 AM local time (not midnight). Activity before 2:00 AM belongs to the prior day.
2. **Daily Ledger Calculation**: Sales = `(Opening + Receipts - Closing) * Price`.
3. **Closing a Day**: Auto-fills empty closing counts to `Opening + Receipts` (0 sales), updates master stock, locks day, sends Termii SMS.
4. **RBAC**: Owner has full access; Staff is strictly restricted to current day ledger table (prices, revenue, history, settings completely hidden).

## Git delivery
Commit and push within the same work package. A change that exists only on a local branch is not delivered. Push every commit you create unless the user explicitly asks to hold it, and report the pushed SHA and branch. Never force-push or rewrite shared history without explicit authorization. If a push fails, say which commits remain local instead of reporting delivery.

## Verification Commands
- **Backend**: `cd backend && go test ./...`
- **Frontend**: `cd frontend && npx tsc --noEmit && npm run lint`
