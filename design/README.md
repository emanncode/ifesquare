# Design workspace

Status: reset 2026-12-09; strict design standard adopted 2026-12-10.

The previous `*.pen` files were empty placeholders (0 bytes) and the earlier dashboard mockup was removed. None of them were design evidence.

The current UI is under redesign and is **not** an approved design basis.

## Required design sequence

Every user-facing visual decision follows the canonical **Design reference standard (strict)** and the shared `design-methodology` skill. The order is fixed:

1. **Screen contract** — purpose, entry, exit, content, actions, states, permissions, traced to the approved workflow.
2. **Wireframe** — structure and hierarchy only. No brand colour, component styling, or final type.
3. **Foundations** — one reference set per family: colour roles, border, radius, type, spacing, elevation, icon weight. Each family's set includes shipped screens from visibly different products, not variations of one look, so the values are a real choice. Values chosen only after the set is reviewed.
4. **Leading set** — ten to twenty components covering every screen in scope, listed and frozen with a date.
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
- Free sources only: no paid subscription for reference work. Consumer patterns start with Pixlpin and business-tool patterns with SaaSFrame; when the first source does not carry the element, other free galleries are used. A paid platform may contribute only its free samples, never a trial needing payment details. Capture in the signed-in Chrome reference profile, because a logged-out "not found" is not "not found".
- If a reference cannot be opened, say so and ask for a capture. Do not substitute invented UI.
- Canvas composition, in every `.pen` file: evidence sits directly on the canvas, with no card, panel or decorative background behind it. A background belongs only behind text, and only as much as the text needs. Whitespace separates groups; a gap is text, never an empty card. The rule governs the surface around artifacts, not the product inside a wireframe box, component specimen or screen. Global rule — see the canonical page.
- Pen canvas stays in light mode: the app theme draws the canvas and page fills are ignored, so dark ink text would vanish in dark mode. Product dark mode is shown inside dark specimens, never by flipping the canvas.

Records live in the project's Notion **Design Record**, not in chat and not in this folder. Pencil is an optional authoring tool; the reference and approval requirements are not optional.

## Current constraints

- **Identity:** a fresh visual direction, but derived from references, not invented. The name and logo are retained.
- **Design target:** 440 pt, using the shared kit's iPhone 18 Pro Max light frame (440×956; 62 pt top and 34 pt bottom insets). Verify 390 px in the browser rather than shrinking the 440 chrome.
- **Platforms:** iOS first. Android is deferred for the pilot; no Android chrome is drawn until the shared kit has labelled Android specimens.
- **Files:** `ifesquare-reference.pen`, `ifesquare-wireframe.pen`, `ifesquare-components.pen`, `ifesquare-screens.pen`. The reference file is the reference library and the in-review canvas: captures, provenance boards and clearly marked, dated unapproved foundation or component proposals stay there until owner approval. Approved foundations and approved components both live in `ifesquare-components.pen`; there is no separate foundations file, and nothing unapproved goes in there or in `ifesquare-screens.pen`. All four exist from the moment the stage opens, because a stage that is open but invisible reads as missing work. Creating a document is an owner action in pen.dev: the canvas API writes only into an open document, and a path that does not exist resolves to the most recently focused document instead of failing, so an agent must never attempt to create one by writing. An empty stage file carries a title plate naming what it owns and stating that nothing in it is approved; a 0-byte placeholder is never committed. Plain `.pen` files do not share live component instances. The tool documents a `.lib.pen` library mechanism: convert the components file to `.lib.pen` only after the leading set is frozen and approved (conversion cannot be undone), have the screens file import it, verify on the installed tool version, and do not promise live propagation while both files are open; otherwise use a recorded copy/sync step.
- **Component file content (owner, 2026-12-16):** `ifesquare-components.pen` holds library items only — names, values, anatomy and usage rules (what each item is and where it is used). No story goes there: reference keys, capture names, provenance or rationale, review options, rejected alternatives and approval history stay in `ifesquare-reference.pen` and the Design Record. The reference file may link to the library; the library does not carry the reference narrative.
- **Addressing rule:** an unopened file can resolve to a different open document, and reads can return another project's content. Open the intended file in pen.dev and confirm its identity by a unique id before writing.
- **Wireframes:** light mode only. Every frame shows its navigation: the bottom tab bar with the current destination marked, a nav bar with back on pushed screens, and cancel on modal sheets. Every declared state (empty, loading, error, offline, closed, archived) gets its own frame.
- **Navigation pattern (decided 2026-12-11):** four peer destinations — Today, Catalog, History, Settings — carried by a bottom tab bar on the phone, becoming a left rail on expanded desktop. A nav bar appears only on pushed screens for title and back. No hamburger and no avatar-as-primary-navigation; the avatar may open Settings at most. Navigation routes only and never acts — rule: canonical workflow, section **Navigation semantics**.
- **Reference sources:** ranked, highest rank that shows the element wins. Rank 1 live product; rank 2 shipped-screen galleries (consumer patterns start with Pixlpin, business tooling with SaaSFrame; then Pinterest, Dribbble, Refero, Nicelydone, public product pages); rank 3 app-store listing screenshots, eligible but never the top source — only an unframed, un-annotated in-app screen, labelled a vendor capture, anatomy and measurement only, never evidence of states, flows or interaction, never the only reference and never more than half the set; rank 4 concept work, single element only. A store product page or screenshot pack is not a reference. If the sources tried do not show the element, keep looking on other sites rather than settling for a near match.
- **Icons:** Font Awesome Free (Free plan) **Classic Solid**, always the `fill`/solid style. No outline, duotone, or brand-icon sets without a recorded decision.
- **Access:** the shared kit is open; record its version or access date beside copied specimens. Do not fork the kit into a project file.
- **Approval:** the owner accepts the screen contract, wireframe structure, each foundation family, the leading set, each component, and the final screens before promotion.

New screens belong here only after approval, with the approval recorded in Notion and linked from the relevant Linear issue.
