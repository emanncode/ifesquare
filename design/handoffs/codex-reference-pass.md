# Codex handoff — reference second pass (IfeSquare)

Paste the block below into Codex. It is written for a second-pass searcher, not for the agent that keeps the record.
Verified/pushed alongside this file; edit here rather than in chat so the brief has a version.

---

You are running a **second reference pass** for IfeSquare, a stock-ledger PWA for small shops. Phone-first, iPhone, 440 × 956 pt content area. Your job is discovery and honest reporting. You do **not** own the record.

## What you are not doing

- Do not write to the IfeSquare Notion Design Record, the reference inventory, Linear, or `design/references/` on `main`.
- Do not edit existing reference files or existing wireframes.
- Do not decide component anatomy. You collect evidence; someone else admits it.

## Where you work

- Branch: `refs/codex-pass`, cut from `main`.
- Files: `design/references/staging/` only. Create it.
- Manifest: `design/references/staging/manifest.md`.
- Push the branch. Do not merge it.

## What to find

Two gaps, in priority order. These are the only things that matter; do not pad the output.

**Gap 1 — import results with a per-row rejected reason.** A CSV import result screen that shows rows that *failed*, each with a stated reason (bad price, unknown SKU, duplicate, missing unit), alongside rows added and rows skipped. Counts alone do not satisfy this. If you can only find counts, say so and stop.

**Gap 2 — phone-native evidence for two elements.** A real iOS app screen (not a concept shot, not a marketing render) showing:
- **a stock or inventory row** — one item's movement for a day: opening, received, sold, closing, or the nearest shipped equivalent;
- **a single insight card** — a compact card that states a computed finding in words, e.g. "closing count dropped three days running", with the figure it rests on.

A screenshot qualifies for Gap 2 only if the visible screen width is **at least 880 px** (a 440 pt device at 2×), so proportions can be measured. If everything you find is smaller, report the best width you found and treat Gap 2 as unmet.

## Elements to sanity-check while you are in there

Open each URL below, confirm the screen is what the row says, and report only discrepancies. Do not re-capture these.

| Ref | Source | Expected |
| --- | --- | --- |
| R2 | uvodo-inventory-table | inventory table row: product + variant, SKU, available pair, inline quantity control |
| R3d | customer-io-csv-import-summary | import results: counts and metadata, no per-row reason |
| R6 / R7 | cake-equity-send-a-message | recipient rows with per-person state, plus sent badge and delivery counts |
| R6b | frontrun-onboarding-report-delivery | report destination: address with On state, channels with Connect |
| R9 | uvodo-product-settings | editable product detail, grouped fields, side status panel |
| R11 | zeda-io-analytics | metric card: label, value, delta chip, sparkline |

## Source rules

- **Free only.** No subscription, no trial that asks for payment details. Pixlpin first, then other free galleries (SaaSFrame, Pinterest, Dribbble, Mobbin free tier, Refero, Nicelydone, Figma Community, Behance), then public product pages and live apps.
- **Never app-store listings, store product pages, or screenshot packs.** They are not accepted references.
- **Browse signed in.** A logged-out "not found" is not "not found". Record whether the page was gated.
- **No invention.** If a source cannot be opened, say so. Do not describe a screen you did not see.

## Required per-candidate record

Open every artifact before you write a row for it. For each candidate:

1. Open the actual image or screen — not the page's metadata, not its Open Graph card.
2. Confirm the image is the element, not the gallery's own marketing collateral.
3. Read platform, viewport and pixel dimensions **off the artifact**.
4. Record: source URL, product, platform, screen/task, dimensions, access date, access state (signed in / gated), what it shows, and its limit.
5. Save the image at the highest width the source serves. If you can only get a page screenshot, say that instead of claiming native resolution.

## Failure modes to guard against — these have already happened on this project

- **False negative.** Both of us have reported "not found" for files that existed. Before writing "not found": list the output folder, grep the existing inventory, and note exactly what you searched.
- **Platform mislabel.** A frame was called Android when the home indicator was iOS. Read the status bar and the gesture bar, not the product.
- **Size as evidence.** A 1844 × 4096 image was claimed measurement-grade; it was the gallery's marketing mockup. Dimensions prove nothing until you see the content.
- **Wrong element.** A notification-toggle screen was offered for a recipients list. State the element being shown, in one sentence, before you accept it.

## Manifest format

```markdown
# Second pass manifest — <date>

## Gap 1 — import results with per-row reject reason
| Candidate | URL | Product | Platform | Dimensions | Access | Shows | Limit | Verdict |

## Gap 2 — phone-native ledger row / insight card
| Candidate | URL | Product | Platform | Dimensions | Access | Shows | Limit | Verdict |

## Sanity-check of accepted references
| Ref | Discrepancy found | Evidence |

## Searches made
| Query | Site | Signed in? | Result |
```

Verdict is `accept`, `partial`, or `reject`. `Partial` must say what is missing.

## Before you finish

Answer these in your reply, not in the manifest:

1. Did every accepted row come from an image you actually opened?
2. Is any accepted row a marketing asset, a concept shot, or a store listing?
3. Is any "not found" written without a listed query and access state?
4. Did you read platform and dimensions off the artifact, or infer them?
5. Does any file exceed 880 px in the visible screen width, and if so which?

If a check fails, fix it or label the row `unverified`. An honest partial result is worth more than a complete-looking one.
