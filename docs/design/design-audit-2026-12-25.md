# Design Audit — IfeSquare (2026-12-25; revised 2026-12-26 after full grimlaw review)

Read-only audit of the IfeSquare design artifacts against three standards:

1. the strict **Design reference standard** on the canonical Cross-Project Workflow page (currently **Workflow v1.4, 2026-12-23**),
2. the **grimlaw** pack "Daniel's design rules" used through `grimlaw brief` (the personal book `/home/emanncode/grimoire` has no project atoms), and
3. **product truth** recorded in the IfeSquare MVC Requirements & Workflow Map and Design Record.

**Status: audit report only.** Nothing was approved, promoted, reopened or changed outside this report. No `.pen` file, Notion page, Linear issue, reference capture, wireframe, component or screen was modified. The only repository change in this revision is this report.

**Governing standard note.** IfeSquare's Design Record records `Workflow version followed: v1.1 (2026-12-16)`. The canonical page is now v1.4 (2026-12-23); the differences that touch this audit are v1.3's motion practice (motion language as a foundation with recordings/live observation, layer roles, per-component specs and running-artifact verification) and v1.4's MVP and first-version design track (a standing, registered exception mode). No IfeSquare record registers that track, so **strict remains the governing standard**. The track would still require motion, accessibility, product truth and verification; it is not a waiver of the findings below.

## Audit verdict

- **Do not restart the design.** The screen contracts, reference discipline, foundation token set, data-honest copy, 30 wireframe structures and evidence records are a strong base. No artifact claims an approval or test that did not happen. The correct response is targeted **reopening and correction of approved work**, not a rebuild.
- **The design gate remains blocked.**
- **Approved work is not grimlaw-clean.** A full top-to-bottom review of the approved wireframes, foundations, leading set and the seven unapproved proposal plates found failures in approved work, not only in the open component gaps:
  - **`screens.no-divider-line-stat-strips-or-number-label` fails on four approved screens.** `S2`, `S4a`, `S5b` and `S6a` put `Revenue` and `Units` together as a two-metric label+value strip. The law is a NEVER: lead with one big number and fold the rest into a sentence.
  - **`screens.a-new-screen-needs-a-signature-moment` and `visual.expressive-not-loud` are unmet.** The approved screens are built from stock rows, forms, small summary numbers and grey buttons; none has the huge type moment or single expressive idea the law requires, and the quiet ledger never becomes a signature screen.
  - **`layout.feedback-never-moves-the-layout` fails in `S1c`.** The error banner and field error are in normal layout flow; `Field — Email` grows from 64 to 88 high and pushes the rest of the form down. The same state also repeats the error in the banner and under the field, breaking `words.dont-say-what-the-screen-already-shows`.
  - **`screens.no-app-name-inside-app-screens` fails in `S9a`.** Provider body: "No request was made. These findings are calculated by IfeSquare itself."
  - **`words.short-and-plain` fails across the approved wireframes.** Explanatory subtitles/hints appear on `S1a`, `S1b`, `S3b`, `S4a`, `S5b`, `S8a`, `S9a`, `S9c` and `S9d` (e.g. "Set up the shop this device will run.", "Shown in today's ledger as soon as you save.", "Notes are informational. They are not warnings and do not mean something is wrong."). Some carry necessary product truth; those need a deliberate recorded decision rather than being left as if compliant.
  - **`S9b` uses unexplained statistical jargon:** "Median closing 22 · MAD 0". A non-expert small-shop owner cannot read "MAD" at a glance (`would-a-non-expert-read-it-right-at-a-glance`).
  - **State coverage is incomplete.** Only Today and Investigator have loading skeletons; Catalog, History, Settings, Report delivery, Finding detail and Closed day lack loading/error/offline states; Add product, Edit product and Correct entry lack validation-error states. `S2e`'s skeleton shows only two rows while the loaded ledger has three products, and `S9d` stacks an "Analysing…" panel on top of three skeleton rows. The approved Motion foundation also lacks the 300 ms delay, skeleton shaping and reduced-motion alternatives the law and canonical v1.3 require.
  - **`S9` chrome is inconsistent across its own states.** `S9a` and `S9b` use a pushed nav bar with back arrow, while `S9c` and `S9d` use an in-page large title and no back arrow. No approved wireframe shows how Investigator is entered; `S9a`'s back arrow implies a parent the wireframes never show.
  - **`S4a`/`S5a`/`S5b`/`S6a` recipient data contradicts itself.** `S4a` says additional recipient 2 is "not configured", but `S5a` says the report is emailed to "Owner and 2 recipients" and `S5b`/`S6a` say "3 recipients". The S2 sample ledger also does not match the S4a/S5a/S5b/S6a scenario. These are sample-data/product-truth failures, not legal copy choices.
  - **`layout.a-fields-hint-sits-right-under-the` fails in the approved auth wireframes.** The password rule appears only as placeholder text inside the field ("At least 8 characters"), not as a persistent hint under it.
  - **Empty states mix alignment.** `S2b` and `S3f` left-align title/body/link inside a 400-wide box but centre the 200-wide primary button (`alignItems: center`). The lens `is-it-aligned-on-what-is-drawn` requires one left edge for the group; the visual inspection confirms the mismatch.
  - **Wireframe tap-target geometry is below the 44 pt minimum if treated as final.** Tab rows are 64×40, the Review chip is 64×20, and text actions such as Retry, Save, View, Restore, Cancel and Archived products have no 44 pt hit area specified. The approved foundations do state 44×44 minimum, so this must be corrected in components and not carried forward from the wireframes.
  - **Unresolved classification:** `S5a` shows a full-screen close-day confirmation with `Cancel` at top left, not a centred destructive card or a `×` at top right. If Close day is a destructive confirm/dialog, `states.destructive-confirms` and `interaction.dialogs-close-from-a-×-at-the-top-right` fail; the owner must decide whether it is a full-screen task page or a dialog.
- **None of this is a reason to restart the design.** Fix the approved structure in place and reopen the affected approvals; keep the accepted contracts, references and tokens.

**Proposal status (unchanged).** Seven of 18 components have proposal plates marked `PROPOSED 2026-12-18 · AWAITING OWNER DECISION · APPROVER: —`; zero components are approved or promoted. Eleven components have no proposal and keep named reference gaps. `ifesquare-components.pen` contains only the approved foundations; `ifesquare-screens.pen` is the 1,094-byte title-plate placeholder with no screens. EC-114 is In Progress and EC-115 is Todo/blocked.

- **Proposal-specific findings remain:**
  - **#10 Status badge/chip is labelled Ready with no phone-native chip reference.** All three references (R7 Cake web, f1 Stripe web, R3d Customer.io web) are desktop/web; the plate says "no phone-native capture exists". The project's coverage notes treat missing phone-native captures as gaps for other components, so calling #10 Ready is inconsistent unless the owner records why desktop references suffice.
  - **#17's evidence-detail screen rests on concept-grade R12 only.** R11b is the only phone-native written-finding reference; R11 is a metric card the plate itself rejects as a finding. Neither #10 nor #17 is strict-complete without shipped phone-native evidence or a recorded scoped exception.
  - **Proposal token defects:** #03 label `16/20 600` vs approved Button `15/20 600`; #08 and #17 quiet-panel radius `12` vs approved radius scale 6/16/24/pill; #17 `13/18` normal weight, `15/20 600` section title, off-scale `14–16`, `8–10`, `12–16`, `4×10` and 2 pt leading-rule radius; #02 `12/16 600` active tab and `15/20 400` inactive rail labels. The leading-set board's "No new colour, type size, spacing or radius value is introduced here" is inaccurate while these stand.
  - **Plate 02 specimen pre-empts its own open question:** the rail shows the shop name "Ife Square" while the plate says whether the rail shows the shop name is not fixed by the approved wireframes.
  - **All probe states/caveats disclosed on the plates remain valid:** #01/#03 quiet text actions and modal text Cancel outside the frozen Button variants; #04 white 44 pt circular back button on a hairline; #08 quiet nested panel from concept R4 + wireframes; pressed states absent from every opened reference.

**Canonical and record findings (not grimlaw, still open):**

- **Reference canvas composition** breaks the canonical global rule in three places: Reference library (36 white frames), Leading-set board (25 white cards) and Component sweep (10 top-level white plate cards enclosing evidence and specimens); white product-specimen cards inside proposal plates are legitimate. Foundations evidence has 0 white cards and follows the rule.
- **R3c provenance dimension mismatch:** `r3c-import-entry-loops.png` is `960×543` on disk; library note, Design Record §K and `docs/tech-logs/2026-12-11.md` say `960×509`.
- **Design Record §B reference register is empty** and most legacy R1–R14 notes lack source URL and per-capture access date; §F reopen list is empty; most provenance is scattered across tech logs and plate prose.
- **Capture-route conflict:** canonical v1.4 and `design/README.md` line 29 say capture work runs in the owner's signed-in Chrome profile; the 2026-12-18 Pass 3 handoff and current working rule say built-in browser/web tools only, never local Chrome/Chromium/Playwright or the owner's profile.
- **Workflow version drift:** Design Record records v1.1 (2026-12-16); canonical is v1.4 (2026-12-23). No MVP/first-version track is registered; strict remains default.
- **Motion foundation is not strict-complete:** panel 07 is `FUNCTIONAL DEFAULTS ONLY` (120/180/240 ms, ease-out, reduced motion, no decorative loops). It lacks motion references (recordings/live observation), travel/transform limits, stagger/delay, direction/origin, energy/restraint, what-never-moves, interruption/handoff, performance constraints, layer roles, per-component specs and running-artifact verification. Option A was approved 2026-12-18, before v1.3 (2026-12-22); it is not retroactive evidence.
- **Contrast note overstates one margin:** `#6B7078` on `#F8F8F6` computes 4.69:1, not the board's "≥4.7:1" (still passes AA 4.5:1). Destructive computes 7.62:1 vs recorded 7.6:1 — rounding only.

## Method and evidence (all read-only)

- **Disk state checked before and after the audit; the `.pen` files were not written by this audit** (hashes and mtimes unchanged after all read-only reads and exports to `/tmp`):

  | File | Bytes | mtime (2026) | SHA-256 |
  | --- | ---: | --- | --- |
  | `design/ifesquare-reference.pen` | 398,574 | 12-19 15:08:22 +0100 | `a84759e4e4d099974f1c31705c29381bb22b871e101e68085a73536e6eb1adb3` |
  | `design/ifesquare-wireframe.pen` | 1,324,347 | 12-11 14:14:56 +0100 | `cc58b9b45c725e2f25e3d7148d2ec970f17cd1f2a9c0952419a87d0f6cdff2bd` |
  | `design/ifesquare-components.pen` | 139,009 | 12-16 16:58:44 +0100 | `88e718e78cdf4f21166f1a73400a2f9c1627ab6272775fedea8ebe4452ff5e75` |
  | `design/ifesquare-screens.pen` | 1,094 | 12-16 01:36:02 +0100 | `c57e22b45a495b90ee787f3b4d224b4b5bed59f1e9d18d41c003ab1346c7a7f0` |

- **Pencil MCP read-only scans** (`tools.pencil.execute` with explicit `file://` URIs; no save/insert/update calls):
  - `ifesquare-reference.pen`: 4 pages (Reference library, Foundations evidence, Leading set, Component sweep), 725 nodes / 246 frames / 475 texts / 26 image fills, Inter only, 0 Pencil-flagged problems. 21 component reference items plus 5 foundation captures = 26 PNGs on disk, consistent with library title "21 captures".
  - `ifesquare-wireframe.pen`: 30 screen frames plus one set plate, 1,937 nodes / 686 frames / 475 texts, Inter only, 0 image fills, 16 heuristic "partially clipped" flags (11 input frames, 3 offline field frames, 2 note chips); spot geometry and viewed exports show no clipping.
  - `ifesquare-components.pen`: 1 page, 261 nodes / 108 frames / 152 texts, Inter only, 0 problems; foundations only, no component masters.
  - `ifesquare-screens.pen`: title plate only, 0 frames.
- **Geometry and text reads**: all wireframe screen text and node geometry (headers, tabs, chips, fields, metric blocks, empty states, loading skeletons, S9 chrome); foundations panels 01–07; proposal plate text and specimen type; reference library notes; white-frame counts on every reference page; contrast ratios recomputed from approved hex pairs (white/action 4.80:1; white/ink 18.26:1; secondary 6.03–6.42:1; muted `#6B7078` on `#F8F8F6` 4.69:1; success 7.95:1; warning 6.59:1; destructive 7.62:1; info 7.75:1; neutral chip 5.35:1; action text on surface 4.51:1).
- **Visual inspection:** all 30 wireframe screen frames were exported read-only to `/tmp/ifs-grimlaw/wf/` and viewed in five contact sheets; all seven proposal plates (01, 02, 03, 04, 08, 10, 17) were exported read-only to `/tmp/opencode/ifs-audit/` and viewed. Foundations and reference-library pages were read via Pencil text/geometry plus the prior screenshot records. No device or live browser rendering was done.
- **Grimlaw:** `grimlaw brief` was run for the full-artifact review; the full law list (`views/laws.md`, 119 laws) and all 12 lenses were read. No live browser was launched.
- **Notion and Linear:** canonical Cross-Project Workflow page (v1.4, 2026-12-23), IfeSquare Design Record (`432062dc049a81af812ff691208ada8f`, content dated through 2026-12-19, recording `Workflow version followed: v1.1 (2026-12-16)`), and MVC Requirements & Workflow Map (`431062dc049a811596c5d9f24c571010`); Linear EC-114 (`05b3e835-6dcb-4531-a50b-2711805ca84d`) is In Progress (updated 2026-12-19) and EC-115 (`37dda744-e2a2-4a94-b719-37b7acd8b0c3`) is Todo (updated 2026-12-17).
- **Not verified by this audit:** live interaction, runtime touch targets, screen-reader output, device rendering, motion playback/reduced-motion behaviour, keyboard/scroll gesture conflict, low-end-phone frame rate and whether every legacy capture was opened by its original collector (that rests on the recorded admission logs). Static screenshots and geometry are not usability, interaction, accessibility or motion evidence.

## 1. Reference-standard audit by gate (canonical v1.4)

| Gate | Evidence opened | Result vs strict standard |
| --- | --- | --- |
| Screen contracts (S1–S9) | Design Record §A; MVC Requirements & Workflow Map §§3–8 | **Pass** — accepted 2026-12-10. |
| Wireframes (30 frames) | Design Record §§D, G, K; all 30 exported and viewed; node geometry/text scan | **Approved 2026-12-11, now fails multiple grimlaw laws in approved structure** — 440×956 inner template with 62/34 insets inside 490×1000 bezel; 30 frames cover the nominal happy paths and the Today empty/closed/offline/loading/error states. Fails: stat-strip NEVER (S2/S4a/S5b/S6a), signature moment (all), feedback reflow + duplicate error (S1c), app name (S9a), explanatory copy (multiple), password hint placement, incomplete state coverage, S2e/S9d skeleton defects, S9 state chrome inconsistency, empty-state alignment, sub-44 wireframe targets. |
| Foundations (7 families) | `components.pen` full text/read of panels 01–07; `reference.pen` Foundations evidence page; Design Record §C | **Pass for colour, type, spacing, radius/border, elevation and icons; motion not strict-complete.** Six families cite five captures from five different products (f1 Stripe, f2 Monzo, f3 Notion, f4 Gumroad, f5 Lightspeed); all dimensions match disk and contrast pairings pass AA (muted margin note above). Motion has 0 motion references; defaults omit 300 ms skeleton delay, shimmer policy, layer roles, per-component specs and running-artifact verification. Tabular numerals are asserted but not verified against Inter Variable. |
| Leading set (18 frozen) | Design Record §D; leading-set board structure/text | **Pass as scope decision; approved 2026-12-17** — Quantity stepper, Toast/save confirmation, Filter tabs/segmented control deferred; R6/R9 accepted as desktop-only rail anatomy. |
| Component sweep — 7 proposals | All seven proposal plates' text, geometry, specimen type and rendered images; Notion §E | **In review, 0 approved.** Proposals are dated, marked NOT APPROVED, kept in the reference file. #01/#02/#03/#04/#08 have 3–5 references from different products with disclosed limits. #10 labelled Ready with three desktop/web refs and no phone-native chip; #17 evidence-detail order rests only on concept-grade R12. Token defects in #02/#03/#08/#17; plate 02 specimen pre-empts open question. |
| Component sweep — 11 open | Design Record §D gaps; sweep summary plate; wireframe state inventory | **Unmet, correctly left open.** No proposal: #05, #06, #07, #09, #11, #12, #13, #14, #15, #16, #18. No capture at all: loading skeleton (#15), inline validation error (#05). Under-referenced: switch row (#06, 2), empty state (#14, 1), dialog/bottom sheet (#16, 2). No phone-native capture: #05, #06, #07, #09, #11, #12, #13, #14, #18. Import results lack a phone-native result and a single screen with added + skipped + failed together; ledger movement lacks a daily opening→closing phone capture. |
| Assembly / screens | `ifesquare-screens.pen` read | **Correctly not started.** 1,094-byte title-plate placeholder, 0 frames; EC-115 Todo/blocked. |
| Promotion | `ifesquare-components.pen`; screens file; reference file pages | **Pass — 0 components promoted.** Approved foundations live in the library file; proposals remain on the reference page; screens file empty. |
| Motion foundation and specs | `components.pen` panel 07; Design Record §C/§E; canonical v1.3 | **Not strict-complete.** Only timing defaults exist; no motion references, layer roles, travel/transform limits, stagger/delay, direction/origin, energy/restraint, what-never-moves, interruption/handoff, performance constraints, per-component specs, skeleton timing/shimmer policy or running-artifact verification. |
| Canvas composition and records | White-frame counts on all reference pages; library item notes; Design Record §§B, F, K; `design/README.md` vs handoff; canonical v1.4 | **Fails composition on three boards; records incomplete.** 36 white cards on Reference library, 25 on Leading-set board, 10 top-level white plate cards on Component sweep; §B register empty; §F reopen list empty; R3c mismatch; legacy URLs/access dates incomplete; capture-route conflict; workflow version v1.1 vs canonical v1.4. |

## 2. Grimlaw laws and lenses — full pack review

### Applicable laws

Statuses: **Pass**, **Fail**, **Incomplete** (not yet designed/verified), **N/A**.

#### Process

| Law | Status | Evidence / required action |
| --- | --- | --- |
| `process.references-first` | **Incomplete** | Foundations cite 5 captures and the 7 proposal plates cite 3–5 each, but 11 of 18 components have no proposal/reference; approved wireframes rely on unreferenced anatomy for loading skeleton, inline validation, switch row, empty state, dialog and more. |
| `process.never-invent-product-screens` | **Pass** | 30 frames map to accepted S0–S9 contract; no assembly. Entry route to Investigator is missing, but no screen is fabricated. |
| `process.when-a-design-exists-the-app-is` | **Not verifiable** | No implementation/screens exist yet. |

#### Visual

| Law | Status | Evidence / required action |
| --- | --- | --- |
| `visual.a-concept-is-never-drawn-literally-and` | **Pass / N/A** | No illustrative concept or costume metaphor. |
| `visual.avoid-the-ai-look` | **Pass** | Approved palette is neutral surfaces + one indigo action + semantic signals; no cream/orange/serif theme, glossy 3D or pale selected state. |
| `visual.real-photos-only` | **Pass / N/A** | No AI imagery; no photographic fills in product specimens; captures are real files. |
| `visual.expressive-not-loud` | **Incomplete / Fail** | Restraint is satisfied (no colour slabs), but the ALWAYS positive half — energy from composition and a signature moment — is absent across approved screens. |
| `visual.one-consistent-theme` | **Pass at foundation level** | One accent, one radius scale, semantic colours only as small signals. Proposal deviations are not approved. |
| `visual.stable-section-backgrounds` | **Pass** | One page/card scheme; grey empty-state panels are structural wireframe placeholders, not confirmed final section colours. |
| `visual.the-backdrop-never-costs-legibility` | **Pass / N/A** | No photo/brand backdrop; approved text pairs pass AA (muted 4.69:1 is still above 4.5). |
| `visual.the-same-craft-all-the-way-down` | **Pass at schematic level** | Settings, Archived and terminal screens receive the same wireframe effort; state coverage gaps are counted under states laws. |
| `visual.restrained-warmth-not-cute` | **Pass** | Plain ledger language, no jokey copy. |

#### Layout

| Law | Status | Evidence / required action |
| --- | --- | --- |
| `layout.a-chip-or-pill-label-never-breaks` | **Pass at proposal/wireframe level** | #10 chips are single-line; specimen rows wrap whole rows; #10 labels are read-only, not filters. |
| `layout.feedback-never-moves-the-layout` | **Fail — approved S1c** | Error banner (392×56) sits in vertical auto-layout flow before fields; `Field — Email` is 392×88 vs 64 in S1b; fields and Sign in move down. Field error must float and clear as typing resumes. |
| `layout.never-squeezed` | **Pass at static overview** | No cramped rows, mid-word breaks or overflowing product text found in viewed exports; a 390 px/device check is still required. |
| `layout.a-cards-text-sits-together` | **Pass at wireframe overview** | Cards hug their title/meta/amount content; no fixed empty text band found. #11/#12 remain unproposed. |
| `layout.a-fields-hint-sits-right-under-the` | **Fail — auth wireframes** | Password rule appears only as in-field placeholder ("At least 8 characters") on S1a/S1b/S1c, not as a persistent left-aligned hint below the field. |
| `layout.a-frames-number-is-not-an-excuse` | **No additional confirmed failure** | S1c is the confirmed rhythm break; no other phone-readability defect proven from static geometry. |
| `layout.a-list-row-breathes-inside-its-card` | **Pass at wireframe overview** | S7b and S9a rows have clear vertical difference between lines and card edges; #11/#12 not designed. |
| `layout.an-empty-states-picture-sits-with-its` | **Not assessable** | Empty states have no invented art; #14 has 1 reference and no proposal, so art placement is unset by design. |
| `layout.cards-side-by-side-are-one-unit` | **Pass at wireframe overview** | Two-up summary block is one container with shared height; no mismatched card heights found. |
| `layout.centre-what-should-be-centred` | **Pass at static overview; runtime unverified** | Buttons and tab icons centre; no confirmed mixed icon source. Empty-state CTA alignment is recorded under the alignment lens. |
| `layout.section-headings-on-one-screen-share-one` | **Pass** | Settings section headings use one modest style; no competing section sizes found. |
| `layout.a-busy-settings-section-puts-its-title` | **Pass** | S8a Settings puts each section title and description above its full-width controls; no squeezed title column. |
| `layout.text-follows-its-titles-alignment-and-a` | **Pass at static overview** | Body copy follows left titles; nav titles sit on the back/cancel line in exported frames. Empty-state alignment exception noted in lens. |
| `layout.things-set-side-by-side-always-keep-a` | **Pass at static overview** | Form fields, chips and buttons have visible gaps; empty-state inner padding is 12. |

#### Motion

| Law | Status | Evidence / required action |
| --- | --- | --- |
| `motion.a-skeleton-is-quiet` | **Fail** | `S2e` shows a summary block + 2 row blocks while loaded S2 has 3 product rows + Close day + send action; `S9d` stacks an "Analysing…" message panel over 3 skeleton rows. No 300 ms delay or single-sweep rule in the motion panel. |
| `motion.calm-not-springy` | **Pass on defaults only** | Approved ease-out `cubic-bezier(0.2,0,0,1)` has no overshoot; no per-component specs. |
| `motion.fluid-over-fady` | **Incomplete** | Foundation names timing/easing but defines no movement vs fade rules or component transitions. |
| `motion.numbers-never-shift` | **Incomplete / unverified** | Foundation says "Tabular numerals for money and quantities", but no verification that Inter Variable provides true tabular figures or that implementation enables them. |
| `motion.respect-reduced-motion` | **Incomplete** | Policy says remove non-essential motion; no per-component end-state alternative or running-artifact verification. Canonical v1.3 requires both. |
| `motion.skeletons-shimmer` | **Incomplete** | No shimmer/single sweeping highlight rule; S2e/S9d skeletons are static grey blocks and the 300 ms threshold is absent. |
| `motion.smooth-on-a-low-end-phone` | **Not verifiable** | No running artifact/device measurement. |

#### Interaction

| Law | Status | Evidence / required action |
| --- | --- | --- |
| `interaction.dialogs-close-from-a-at-the-top` | **Open — classification needed** | `S5a` is a full-screen close-day confirmation with `Cancel` top-left, not `×` top-right. If it is a dialog, it fails; if it is a full-screen task page, record that decision. |
| `interaction.judge-an-entry-when-it-is-submitted` | **Incomplete / fail behavior in S1c** | No validation-error states for Add/Edit/Correct entry/Settings; S1c shows both top banner and field error and reflows layout. #05 inline validation reference gap blocks full design. |
| `interaction.nothing-clips` | **Pass on viewed exports; device unverified** | Viewed 30 wireframe exports show no clipped strokes/text; 16 Pencil heuristic flags appear false-positive/non-visual. |
| `interaction.taps-answer-on-the-frame-they-happen` | **Not verifiable** | No interaction implementation/timing evidence. |
| `interaction.what-you-tap-stays-where-you-tapped` | **Pass at wireframe structure** | No list reorder on selection shown. |
| `interaction.a-scroll-never-fires-a-press` | **Not verifiable** | Gesture conflict requires runtime testing; no mobile runtime exists. |
| `interaction.the-keyboard-waits-to-be-asked` | **Not verifiable / not specified** | No autofocus/keyboard behavior defined for auth, add/edit, correct entry or settings. |
| `interaction.every-tap-target-reaches-44-pt` | **Fail as drawn in approved wireframes** | Tab rows are 64×40, Review chip 64×20; Retry, Save, View, Restore, Cancel, Done, Archived products are text actions without specified 44 pt hit areas. Foundations do state 44×44 minimum, so component specs must override wireframe geometry. |

#### Words

| Law | Status | Evidence / required action |
| --- | --- | --- |
| `words.dont-say-what-the-screen-already-shows` | **Fail** | `S1c` repeats the same error in banner title/body and below-field error ("Could not sign in", "Enter a valid email address and try again", "Enter a valid email address"). `S9b` repeats "Bread" in subtitle and `Product: Bread` meta. |
| `words.short-and-plain` | **Fail across approved wireframes** | Explanatory subtitles/hints/eyebrows on S1a, S1b, S3b, S4a, S5b, S8a, S9a, S9c, S9d. Some carry essential product truth (S4a provisional caveat, S5a consequences, S5b resend note, S9b limitations); those need explicit treatment, while removable explanation/hints should be cut. |
| `words.spell-out-physical-actions` | **N/A** | No physical-device actions. |
| `words.name-the-biometric-this-phone-actually-has` | **N/A** | No biometric flow. |

#### States

| Law | Status | Evidence / required action |
| --- | --- | --- |
| `states.no-loading-screen-between-the-user-and` | **Pass at wireframe structure** | S2e and S9d keep title/shell/tabs and use in-page skeletons; no bare full-screen spinner or "Loading…" page. S9d's extra message card is a quiet-skeleton issue, not a shell-blocking screen. |
| `states.every-designed-state-ships` | **Incomplete / Fail** | Only Today has empty/closed/offline/loading/error; Catalog has empty only; History has empty only; Investigator has empty/loading only. Add/Edit/Correct entry lack validation errors; Settings, Report delivery, Day closed, End-of-day report, Archived and Finding detail lack loading/error/offline; Archived lacks empty. Free vs Premium is outside V1 scope. |
| `states.every-page-that-waits-on-data-shows` | **Incomplete** | Only S2e and S9d have skeletons. Catalog, History, Report/Settings/Finding screens that read data have no skeleton design. |
| `states.a-tables-five-states-are-one-family` | **Incomplete** | No shared family across Catalog/History/Investigator; S2f error has no reference number to quote (DEFAULT deviation unless reason recorded). |
| `states.destructive-confirms` | **Open** | S5a close-day confirm is a full-screen consequence page, not a centred card with danger button; archive is reversible and immediate. Classify close day; record deviation if kept. |

#### Screens

| Law | Status | Evidence / required action |
| --- | --- | --- |
| `screens.no-divider-line-stat-strips-or-number-label` | **Fail — approved S2, S4a, S5b, S6a** | Two label+value pairs (Revenue / Units) in a summary block. NEVER law: lead with one big number and fold the rest into a sentence. This is the clearest approved-structure failure and blocks approval of #08/#09-style metric composition. |
| `screens.nothing-is-chosen-before-the-person-chooses` | **Pass** | No fake highlighted first card/option; checked recipients and on switch reflect stated state. |
| `screens.a-new-screen-needs-a-signature-moment` | **Fail — approved S0–S9** | Screens are stock rows/forms/buttons with small type; no huge key figure, expressive focal idea or structure options. `S2`/`S5b`/`S6a` put the largest figures in a small summary block. |
| `screens.a-big-number-stands-alone` | **N/A / pass at overview** | Metric values do not put a unit word beside the number; labels sit above. Stat-strip law still fails. |
| `screens.no-app-name-inside-app-screens` | **Fail — S9a** | "These findings are calculated by IfeSquare itself." Remove app name or record exception. S0 landing is allowed; S1a placeholder and S8a store-name value are user data. |
| `screens.every-tappable-thing-inside-a-box-keeps` | **Incomplete** | Empty-state button is 44 high with 12 px panel inset, but Review/Note chips, Retry, Save, Restore, View and secondary text actions lack explicit 44 pt tap-area/padding specs. |
| `screens.rich-list-items-stop-at-three-lines` | **Pass at wireframe overview** | S7b and S9a rows show at most title, figure/detail and status line; no long expandable rows. |

#### Data-viz

| Law | Status | Evidence / required action |
| --- | --- | --- |
| `data-viz.check-that-the-font-really-has-tabular` | **Incomplete** | Foundations assert tabular numerals; no proof for Inter Variable or Pencil/render font feature; must verify before count-ups or money/quantity columns rely on it. |

### Laws not applicable or not yet instantiated

- **Process:** `process.different-means-different-structure`, `process.add-what-was-asked`, `process.equal-effort-on-options` (not an options exercise).
- **Visual:** `visual.a-map-takes-the-products-theme`, `visual.a-picture-behind-a-section-is-drawn-once`, `visual.centre-a-word-on-its-letters-not`, `visual.icons-hold-their-own-against-their-circle`, `visual.brand-palettes-are-literal-in-light-derived` (no map, picture backdrop, logo wordmark asset, tinted-circle icons or dark mode).
- **Layout:** `layout.a-label-sits-next-to-its-link`, `layout.media-sits-close-under-its-own-text`, `layout.new-blocks-sit-on-the-pages-grid`, `layout.one-arrow-per-meaning-one-inset-its`, `layout.a-list-of-editable-details-is-one`, `layout.the-two-ends-of-a-header-weigh-the` (not instantiated).
- **Motion:** `motion.choices-are-simply-there` (no animated choice reveal), `motion.a-takeover-leaves-the-view`, `motion.backdrops-blur-and-fade-together`, `motion.labels-roll-they-dont-blink`, `motion.morph-one-element-dont-swap-sets`, `motion.celebrations-are-welcome`, `motion.a-scrolling-row-never-draws-its-own`, `motion.follow-the-finger` (not instantiated; not evidence of compliance).
- **Interaction:** `interaction.a-carousel-is-a-real-slider`, `interaction.a-dragged-thing-never-leaves-the-screen`, `interaction.a-state-switcher-is-clickable-tabs`, `interaction.a-date-field-is-our-own-calendar`, `interaction.a-sheet-never-shares-the-screen-with`, `interaction.a-select-is-our-own-searchable-select-never`, `interaction.drags-stop-at-the-edge`, `interaction.hero-art-stays-put`, `interaction.one-sheet-at-a-time-pickers-inside`, `interaction.a-list-beside-a-page-can-be-dragged`, `interaction.search-and-filters-hang-at-the-top` (not instantiated).
- **States:** `states.when-the-user-has-blocked-something-the`, `states.toasts` (SMS is optional, no blocked OS dependency; toast deferred from leading set).
- **Screens:** `screens.progress-never-draws-one-mark-per-item`, `screens.a-new-screen-in-an-existing-product` (new product system; cross-screen consistency reviewed under other laws), `screens.a-sheet-that-asks-you-to-commit` (no purchase sheet), `screens.long-file-names-keep-their-start-and`, `screens.paging-arrows-hug-their-label-and-never`, `screens.show-what-youre-about-to-send-at`, `screens.dismissible-help-comes-back-from-an-info`, `screens.progress-toward-milestones-is-one-track-not`, `screens.what-a-thing-is-comes-first-plain`, `screens.a-dashboard-opens-on-the-work-says` (not a staff dashboard; if later treated as one, Today does not read as a status queue), `screens.after-an-action-show-the-next-steps`, `screens.hub-screens-stay-lean`, `screens.long-documents`, `screens.views-and-filters-live-together-behind-one` (not instantiated).
- **Data-viz:** `data-viz.a-results-page-for-a-client-shows`, `data-viz.for-non-technical-eyes-the-winners-bar-is` (no client report/chart comparison).
- **Brand:** all 7 brand laws — `brand.the-back-of-an-object-is-its`, `brand.a-locked-teaser-is-one-clean-blurred`, `brand.logos-and-letters-are-drawn-never-traced`, `brand.ornaments-are-built-like-the-real-thing`, `brand.the-logo-never-looks-faded`, `brand.a-wordmark-idea-runs-through-the-whole`, `brand.an-app-icons-wordmark-fills-the-tile` (no logo/wordmark lockup, emblem, teaser, app icon or 3D object in these artifacts).
- **Web:** `web.clickable-things-look-clickable-and-pages-never`, `web.a-view-switch-lives-in-the-url` (phone-first PWA; no desktop web page or URL view switch in scope).
- **Typography:** `typography.a-quote-hangs-its-opening-mark-and-wears` (no pull quote).

### Lenses

| Lens | Result | Evidence |
| --- | --- | --- |
| Would a non-expert read it right at a glance? | **Partial / fail** | Shop language is plain in most screens; "MAD 0" (S9b), explanatory sentences/hints and the product-name sentence (S9a) fail at-a-glance plainness. |
| Does it speak the product's own language? | **Mostly pass** | Strong shop nouns: opening, receipts, closing, close day, report, low stock, recipient. Exceptions: "MAD", "Continuity unavailable", some AI/CSV/row language. |
| Could this be anyone's template? | **Not proven / leans yes** | If the logo were swapped, the approved screens are a standard tab bar + form/card list with grey buttons; the one idea only IfeSquare could have is not visible. References are named, but the signature/expressive law is unmet. |
| Does it move, or does it fade? | **Not verified** | Motion foundation has defaults only; no transitions, layer roles or per-component specs. |
| Is the one thing that matters the loudest thing? | **Fail** | Squint at S2/S4a/S5b/S6a: titles and small metric labels compete with no big figure; no huge type moment; many type sizes per frame. |
| Is everything real and true? | **Partial** | Real captures, honest limits and no fake AI claim. Contradictions: recipient counts (S4a vs S5a/S5b/S6a), sample data across S2/S4a/S5a/S5b/S6a/S7b, R3c dimension, and "MAD" shorthand. |
| Will it feel right on the real device? | **Not verified** | No runtime, keyboard, scroll, low-end frame rate, status bar or dark-mode test. |
| Is every state designed? | **Fail / incomplete** | Missing loading/error/offline states across most screens; form validation states absent. |
| Is anything squeezed or floating loose? | **Pass with one alignment defect** | No confirmed squeezed words; S2b/S3f primary button is centred while title/body/link share a left edge inside the same empty-state panel. S1c shifts. |
| Does anything shift, clip or break? | **Shift: fail S1c; clip: none seen; numbers: unverified** | S1c reflows the form; 30 viewed exports show no clipping; chip labels do not wrap; tabular widths not verified. |
| Is it aligned on what is drawn? | **Mostly pass static; one lens defect** | Statically aligned headers, fields, tabs and cards; empty-state CTA breaks the group's left edge; no measured optical/pixel audit done. |
| Is the motion helping the story, or decorating it? | **Not verifiable** | No motion language/specs yet; only default timings and a no-decorative-loops statement. |

## 3. Product-truth audit

**Holds:**

- 30 frames map to accepted S0–S9 contract and cover nominal flows: S0 landing; S1 auth/error; S2 Today open/empty/closed/offline/loading/error; S3 Catalog/add/import/edit/archived/empty; S4 day-so-far/delivery; S5 close/closed; S6 end-of-day report; S7 history/closed/correction/empty; S8 settings; S9 Investigator/finding/empty/loading.
- Copy is product-faithful where it matters: close-day consequences, locked read-only days, email/SMS truth ("SMS · not sent — turned off in Settings"), provisional totals counting only rows with a closing, duplicate/rejected import rows with reasons, and `AI provider: not configured` with "No request was made" (no fake AI claim).
- No staff routes, no payment/Free-vs-Premium scope, no invented metrics presented as live data. All 5 foundation and 21 component reference images are real files on disk; synthetic specimen text is clearly specimen.
- The seven proposal plates record references, chosen anatomy, rejected alternatives, open questions, date and `Approver: —`; Design Record §E matches; Linear EC-114/115 match gate state.

**Flags:**

- **`S4a` vs `S5a`/`S5b`/`S6a` recipient contradiction:** S4a (Thu 10 Dec, before close) lists Owner, Additional recipient 1 (`accounts@shop.com`), Additional recipient 2 "not configured". S5a (Thu 10 Dec close) says report emailed to "Owner and 2 recipients"; S5b says "Email · sent automatically to 3 recipients"; S6a says "Email · delivered to 3 recipients at 18:42". If recipient 2 is not configured, the count is 2, not 3. Make recipient count dynamic or align the scenario.
- **Sample data does not hang together on Thu 10 Dec:** S2 open shows Bread 24/24, Milk 40/40, Water 18/18 (zero sales, totals ₦0/0) while S4a/S5a say 2 products have no closing and S4a reports 24 units/₦19,200 with Bread sold 24; S5b/S6a/S7b close at 46 units/₦26,600 with Bread closing 0, Milk 36, Water 0. Either show different dates/stages clearly or make the scenario consistent, so edge cases visible in one screen remain true in the others.
- **`S1c` error state contradicts layout/plain-copy rules** (see above): duplicate banner + inline error, and reflow.
- **`S9a` says "calculated by IfeSquare itself"** — app name inside app screen; decide rewrite vs recorded exception. Also `S8a` sample store name "Ife Square" is user data but visually indistinguishable from the app name; consider using another shop-name sample in the wireframe.
- **`S9b` "MAD 0"** is unexplained jargon; replace with plain language or explain (e.g. "typical deviation") without adding a glossary.
- **`S9` state chrome inconsistency and missing entry route:** S9a/S9b show a pushed nav bar with back arrow; S9c/S9d show an in-content large title with no back arrow. No approved wireframe exposes a button/link that opens Investigator; S9a's back arrow implies a parent flow that is not in the 30 frames. Decide access route (Today/Settings link, tab subtask or root) and use one chrome across S9a–S9d.
- **Sub-44 pt wireframe targets** (tabs 40 high, Review chip 20 high, text actions) — treat as structure-only and replace with component hit areas; do not approve components that inherit those dimensions.
- **`S1a`/`S1b` password rule** appears only as placeholder; must sit as persistent hint under field; S1c error reflow blocks #05.
- **Proposal evidence/limits:** #10 Ready with no phone-native reference; #17 evidence detail concept-grade R12 only; plates disclose their own limits; token mismatches listed above. These are not approved yet, so they are gates to answer before approval, not approved defects.
- **Records:** §B reference register empty; §F reopen list empty; R3c `960×509` vs actual `960×543`; legacy URLs/access dates incomplete; workflow v1.1 recorded vs canonical v1.4; capture-route conflict; motion foundation incomplete.
- **Review/edit notation:** the prior 2026-12-25 report described wireframes as "structure pass with one law violation" and "one approved wireframe state breaks a grimlaw law"; this full review supersedes that undercount. The correct state is multiple approved-work violations, listed above.

## 4. Where to begin (prioritized, no restart)

Treat existing approvals as **approved but open to targeted grimlaw corrections**. Do not promote any component or assemble screens until the P0/P1 items below are fixed or explicitly decided by the owner.

### P0 — Fix or reopen approved wireframe failures before further approvals

1. **Remove the two-metric stat strip.** On `S2`, `S4a`, `S5b`, `S6a`, replace the `Revenue`/`Units` label+value block with one lead figure and a sentence; use the same decision for `#09 Metric` and `#08` (do not approve #08 as drawn). Record §F reopen entries for the four approved frames and obtain owner approval.
2. **Fix `S1c` sign-in error state.** Use one floating field-error message under Email (no layout shift, clears as typing resumes) and remove the duplicate banner copy; align with the future #05 Form field / #13 Inline alert component references. Record §F reopen entry; do not silently edit the approved wireframe.
3. **Correct approved content and truth defects:** remove/replace app name in `S9a`; replace `MAD` in `S9b`; resolve recipient count and sample-data contradictions across S4a/S5a/S5b/S6a/S7b; decide whether Investigator is pushed from a parent or a root/tab screen, show its entry point, and make S9a–S9d chrome consistent. Record reopen entries/owner decisions.
4. **Trim or explicitly decide explanatory copy/hints.** Remove non-essential explanatory subtitles/hints (e.g. S1a/S1b supporting lines, S3b "Shown in today's ledger…", S9d "Checking closed days…"); keep required product-truth sentences only with an explicit recorded exception if they cannot be shortened. Add no new explanatory copy.
5. **Complete the state matrix and skeleton behavior.** Define loading/error/offline/validation states for Catalog, History, Settings, Report delivery, Closed day, End-of-day report, Finding detail and the Add/Edit/Correct entry forms; use one state family across list screens; add error reference numbers or record why not. Redraw `S2e` skeleton to match loaded S2 (summary + 3 rows + actions as appropriate), remove the redundant `S9d` message card or make the skeleton the single quiet signal, and add 300 ms delay/single-sweep/shimmer/reduced-motion rules to the motion foundation.
6. **Fix form hint and alignment defects:** move password rule under the field as persistent left-aligned helper text; make S2b/S3f empty-state CTA share the text's left edge (or centre the whole empty state—pick one and apply consistently); remove the placeholder-as-rule pattern.
7. **Address the signature moment/expressiveness law.** Decide the one idea/focal figure for the key screens (today ledger, closed/report, landing) with named references; give the key figure a real type moment and build one screen around an expressive idea instead of standard rows. This is a design decision, not a restyle of everything; start with the screens that carry the product promise.

### P1 — Solve or exception the unresolved components and decisions

8. **Keep the 11 open component gaps open** until references exist: loading skeleton, inline validation error, switch row, selection row, metric, ledger movement row, product row, inline alert, empty state, dialog/bottom sheet, import panel. Pass 3 capture retry only when Codex built-in browser/web tools are available; never local Chrome/Chromium/Playwright or owner profile.
9. **Hold #10 and #17 for phone-native/evidence decisions:** open shipped phone-native status-chip evidence for #10, and a shipped evidence-detail screen for #17 (or record a scoped owner exception naming what remains unverified). Relabel Ready consistently.
10. **Reconcile proposal tokens and plate 02** with approved foundations or a dated foundation reopen: #03 label 15/20 600; #08/#17 radius 12; #17 type/spacing/leading-rule values; #02 tab/rail weights; remove "Ife Square" from the rail specimen until decided.
11. **Complete motion foundation per canonical v1.3** or record explicit owner exception: motion references (recordings/live observation), layer roles, travel/transform limits, stagger/delay, direction/origin, energy/restraint, what never moves, interruption/handoff, 300 ms skeleton delay/shimmer, reduced-motion end states, per-component specs and running-artifact verification. Do not cite stills as motion evidence.
12. **Hygiene records:** correct R3c `960×543`; populate §B reference register with source URL/access date/platform/element/works-limit-fit for each reference (write `unknown` where not recorded); fix muted contrast note; update Design Record workflow version (v1.4 or dated reason); resolve capture-route conflict at canonical/README level; remove white evidence cards on the three reference boards per canonical composition rule or record an exception; verify Inter Variable tabular numerals.
13. **Classify S5a** (full-screen task vs dialog/destructive confirm) and record the decision so dialog/confirm laws are not left ambiguous.

## 5. Artifact and repo state

- No `.pen` file was edited, saved or re-exported during this audit; all four SHA-256 hashes and mtimes are unchanged. Wireframe exports went read-only to `/tmp/ifs-grimlaw/wf/` and contact sheets; proposal plate exports went to `/tmp/opencode/ifs-audit/`; neither is in the repository.
- No approval, promotion, Notion update or Linear change was made; EC-114 remains In Progress, EC-115 remains Todo/blocked.
- Working tree was clean on `main` at `f3b9404` before this revision. This revision updates only `docs/design/design-audit-2026-12-25.md` and is pushed on `main`; all four design files are tracked and unchanged.
- The seven proposals remain `PROPOSED 2026-12-18 · AWAITING OWNER DECISION · APPROVER: —` on `ifesquare-reference.pen`; the approved foundations remain the only content of `ifesquare-components.pen`; `ifesquare-screens.pen` remains the 1,094-byte title plate.
- The project's local technical-file log rule was not applied because this task is a read-only audit and only the audit report may be changed.

## Recommended next move

Start with P0 items 1–3 (stat strip, S1c error state, content/truth/chrome corrections) and a single owner review of the full grimlaw list above. These are the approved-artifact failures that must be reopened before any component or screen can be called done. Then fix state coverage/skeleton motion and the alignment/hint defects, settle the signature-moment direction, and only then resume the 11 reference gaps and the seven proposal approvals. Do not restart contracts or redo the whole wireframe set; keep what passes and correct the specific approved structures, copy and records.
