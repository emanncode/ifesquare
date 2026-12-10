# Design workspace

Status: reset 2026-12-09; strict design standard adopted 2026-12-10.

The previous `*.pen` files were empty placeholders (0 bytes) and the earlier dashboard mockup was removed. None of them were design evidence.

The current UI is under redesign and is **not** an approved design basis.

## Required design sequence

Every user-facing visual decision follows the canonical **Design reference standard (strict)** and the shared `design-methodology` skill. The order is fixed:

1. **Screen contract** — purpose, entry, exit, content, actions, states, permissions, traced to the approved workflow.
2. **Wireframe** — structure and hierarchy only. No brand colour, component styling, or final type.
3. **Foundations** — one reference set per family: colour roles, border, radius, type, spacing, elevation, icon weight. Values chosen only after the set is reviewed.
4. **Leading set** — at least ten components covering every screen in scope, listed and frozen with a date.
5. **Component sweep** — three to five references per component, one pass, one recorded decision.
6. **Assembly** — screens built only from settled components. Assembly adds no new visual decisions.
7. **Verification** — contrast pairs, clipping, long text, touch targets, safe areas, and states.
8. **Promotion** — only owner-approved foundations and components enter the library canvas; only approved screens enter the screen canvas.

## Non-negotiables

- No visual decision without a real reference that shows the element, or an earlier approved decision that met the same standard.
- Never cite a source that was not opened. Record product, platform, screen, URL, and access date.
- A screenshot is not interaction, usability, accessibility, or preference evidence.
- Settled means settled. Contradicting evidence goes on a dated reopen list; the owner decides.
- Platform and accessibility requirements outrank a reference.
- If a reference cannot be opened, say so and ask for a capture. Do not substitute invented UI.

Records live in the project's Notion **Design Record**, not in chat and not in this folder. Pencil is an optional authoring tool; the reference and approval requirements are not optional.

## Current constraints

- **Identity:** a fresh visual direction, but derived from references, not invented. The name and logo are retained.
- **Platforms:** iOS and Android are both in scope. The shared OS kit at `/home/emanncode/Documents/projects/allforproj/os-ui-kit.pen` is documented by the shared design skill as covering iPhone/iOS only; Android specimens must be added to the shared kit before Android OS chrome is settled.
- **Access:** the shared kit is not currently open in pen.dev, so its specimens cannot be inspected from this environment. That is a stated access limit, not a reason to invent chrome.
- **Approval:** the owner accepts the screen contract, wireframe structure, each foundation family, the leading set, each component, and the final screens before promotion.

New screens belong here only after approval, with the approval recorded in Notion and linked from the relevant Linear issue.
