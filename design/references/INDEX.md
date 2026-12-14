# Reference index

Every reference in this folder, in one place: what it is, which screen it serves, what job it does, and where its usefulness stops. The canonical record — with the decision each reference fed — is the Notion **Design Record**, section *Reference inventory*. This file is the folder's own index, so the folder is readable without Notion.

Rules for adding to it:

- One file per capture. The ID in the filename is the ID in the record; never renumber.
- The index entry is written when the file is admitted, not later.
- A reference is admitted only after it was opened. Provenance means source URL, access date, and a dimension or hash check.
- If a capture does not show the element it is filed under, it is a near miss, not a reference. Near misses go in the record, not here.

## Navigation

| Ref | File | Serves | Job it does | Limit |
| --- | --- | --- | --- | --- |
| R13 | `r13-bottom-navigation.png` | All four tabs, phone | Shipped four-tab bar: icon plus label, active tab filled. The selected pattern | 2400×1400 frame of the official Slack GIF, decorative bezel included, no status bar |
| R13b | `r13b-tab-bar-contrast.png` | All four tabs, contrast case | Monzo five-tab bar with a raised centre action. Kept to show what this product must not do | Not a pattern. Active-state evidence only |

## Ledger and history

| Ref | File | Serves | Job it does | Limit |
| --- | --- | --- | --- | --- |
| R2 | `r2-inventory-row-uvodo.png` | S2 Today, row anatomy | Product identity, variant, SKU, two stock figures held together, one inline adjustment control | 1600×1042. No movement columns (opening, received, sold, closing). Desktop table |
| R4 | `r4-summary-card.png` | S2 Today, totals | Two stock totals sitting above the rows | Concept shot, low resolution. Not usable for type or spacing |
| R8 | `r8-history-list.png` | S2, S7 History | Dated groups, amount right-aligned, secondary figure beneath, "See all" | Consumer finance app, not a retail tool |

## Import

| Ref | File | Serves | Job it does | Limit |
| --- | --- | --- | --- | --- |
| R3a | `r3a-import-sheet-medusa.png` | S3 import, entry | Title, close, dropzone, template row, Cancel with a primary that stays disabled until a file exists | 960×600. Anatomy only |
| R3b | `r3b-import-mapping-wiza.png` | S3 import, mapping | Info banner, one row per field, dropdown per row, single primary at the end | 960×685. Anatomy only |
| R3c | `r3c-import-entry-loops.png` | S3 import, framing | Multi-step framing: step labels, one job per screen, explicit defer | 960×509. Anatomy only |
| R3d | `r3d-import-results-customerio.png` | S3 import, results | Success banner, created and updated counts, metadata block naming file, rules and skipped warnings | 1600×906. No per-row rejected reason, so results are only partly covered |

## Catalog

| Ref | File | Serves | Job it does | Limit |
| --- | --- | --- | --- | --- |
| R9 | `r9-edit-product-uvodo.png` | S3 edit item | Grouped editable sections, persistent status panel, Save and Preview held at the top, destructive delete isolated at the bottom | 1600×2421. Desktop form |

## Reports

| Ref | File | Serves | Job it does | Limit |
| --- | --- | --- | --- | --- |
| R6 | `r6-recipients-cake.png` | S4, S6 recipients | Named recipient rows with per-person state | 1600×936. No email address shown |
| R6b | `r6b-report-destination-frontrun.png` | S6 report destination | Address shown with an On state, channels carrying Connect, stated route to change it later | 1600×1000. One address, no multi-address management, dark UI |
| R7 | `r6-recipients-cake.png` | S4 delivery, S6 sent state | Same file as R6. Message state, delivery totals, then per-recipient state | No failed or bounced state |

## Findings

| Ref | File | Serves | Job it does | Limit |
| --- | --- | --- | --- | --- |
| R11 | `r11-metric-delta-zeda.png` | S2 insight card | Label with help affordance, dominant value, coloured delta, sparkline | 1600×1764. States a figure and direction, not a written finding |
| R12 | `r12-insight-detail.png` | S9 finding detail | Evidence before interpretation: baseline, current, delta, confidence, possible causes | Dark telemetry concept. Signal visualisation does not transfer |

## Settings and states

| Ref | File | Serves | Job it does | Limit |
| --- | --- | --- | --- | --- |
| R10 | `r10-settings-email.png` | S8 settings | Email field with notification toggles beside it | Desktop matrix is denser than the single switch needed here |
| R1 | `r1-empty-state.png` | S3 empty, S7 empty | Title, supporting line, single CTA | Element only. Layout does not transfer to 440 pt |
| R5 | `r5-confirm-destructive.png` | S5 close day, delete item | Consequence sentence, destructive primary, Cancel. Sets the wording standard | iOS, consumer app |

## Landing

| Ref | File | Serves | Job it does | Limit |
| --- | --- | --- | --- | --- |
| R14 | `r14-landing-hero.png` | S0 landing | Brand, sign-in, headline, description, CTA | Mobile web, not a phone app |

## Gaps

These have no file yet, so the components they serve stay unsettled:

| Ref | Needed for | What would satisfy it |
| --- | --- | --- |
| R3 results | S3 import results | A result screen listing rows that failed, each with a stated reason, beside added and skipped counts |
| R2 phone | S2 row at 440 pt | A shipped iOS screen, at least 880 px wide, showing one item's day movement |
| R11 phone | S2 insight card at 440 pt | A shipped iOS card stating a computed finding in words, at least 880 px wide |

## Provenance of the 2026-12-14 captures

All six were downloaded from `media.saasframe.io` at the 1600 px variant and re-downloaded to confirm. Asset md5 prefixes: R2 `fc841c346e8f436a`, R3d `de98b4ef22864f03`, R6/R7 `f45bc8541b3cfc7f`, R6b `f342dbdd75378afd`, R9 `a9be0811356a8a06`, R11 `d115ab4c86102642`.

Source pages: `saasframe.io/examples/uvodo-inventory-table`, `customer-io-csv-import-summary`, `cake-equity-send-a-message`, `frontrun-onboarding-report-delivery`, `uvodo-product-settings`, `zeda-io-analytics`.
