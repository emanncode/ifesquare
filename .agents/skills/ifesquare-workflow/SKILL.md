---
name: ifesquare-workflow
description: Current implementation and verification workflow for Ifesquare.
---

# Ifesquare Development Workflow

1. Identify affected ledger, RBAC, cache, offline-queue, and rollover invariants before coding.
2. User-facing work needs an approved design before implementation. The current UI is overruled by the 2026-12-09 reset and is behaviour evidence only, not an approved visual basis. Pencil is optional; the design approval requirement is not. Backend-only work may proceed on its approved technical scope.
3. Put schema changes in a new embedded migration; wrap close-day behavior in a transaction; invalidate cache after writes.
4. Keep staff restrictions enforced in the API as well as the interface.
5. For every modified or created file, append the required technical breakdown to `docs/tech-logs/YYYY-MM-DD.md`. Keep this implementation log local; do not sync it to Linear. Put durable product/system decisions in Notion and link them from relevant Linear execution issues.
6. Verify relevant work with `go test ./...` in `backend/` and `npx tsc --noEmit`, `npm run lint`, and `npm run build` in `frontend/`.
