import { useState } from "react"
import { AlertTriangle, BrainCircuit, Loader2, Search } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/Card"
import { CardContent } from "@/components/ui/CardContent"
import { CardHeader } from "@/components/ui/CardHeader"
import { CardTitle } from "@/components/ui/CardTitle"
import { api, errorMessage } from "@/lib/api"

type Finding = {
  id: string
  type: string
  severity: string
  date: string
  product_id: number
  product: string
  summary: string
  evidence: {
    opening: number
    receipts: number
    closing: number | null
    previous_closing?: number
    missing_closed_days?: number
    inferred_reduction?: number
    baseline_median?: number
    baseline_mad?: number
    historical_observations: number
    threshold?: number
    threshold_rule?: string
  }
  possible_explanations?: string[]
  recommended_next_actions?: string[]
  limitations?: string[]
}

type AnalysisResponse = {
  analyzed_at: string
  closed_days: number
  analysis_window: {
    history_start_date?: string
    history_end_date?: string
    findings_start_date?: string
    findings_end_date?: string
    available_closed_days: number
    included_closed_days: number
    analyzed_closed_days: number
    available_observations_in_history_window: number
    included_observations: number
    maximum_observations: number
    limit_exceeded: boolean
    truncated: boolean
  }
  findings: Finding[]
  ai_provider_configured: boolean
  ai_provider_contacted: boolean
  ai_explanation_status: "not_configured" | "not_contacted" | "unavailable" | "available"
  data_limitations: string[]
}

const findingLabels: Record<string, string> = {
  unusual_reduction: "Unusual inferred stock reduction",
  unusual_receipts: "Unusual receipts",
  opening_mismatch: "Opening stock continuity mismatch",
  invalid_arithmetic: "Invalid stock arithmetic",
  missing_closing: "Missing closing quantity",
  insufficient_history: "Insufficient history for comparison",
}

function quantity(value: number | undefined): string {
  return value === undefined ? "—" : new Intl.NumberFormat("en-NG").format(value)
}

export function LedgerInvestigatorCard() {
  const [analysis, setAnalysis] = useState<AnalysisResponse | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function runAnalysis() {
    setLoading(true)
    setError(null)
    try {
      const result = await api<AnalysisResponse>("/api/investigator/analyze", { method: "POST" })
      setAnalysis(result)
    } catch (err) {
      setError(errorMessage(err, "Unable to analyse closed ledger records."))
    } finally {
      setLoading(false)
    }
  }

  return (
    <Card hoverable={false} className="mb-6 rounded-xl border border-border/80 py-0">
      <CardHeader className="flex flex-row items-center justify-between gap-4 border-b border-border px-5 py-4">
        <div className="flex items-center gap-3">
          <span className="flex size-10 items-center justify-center rounded-lg bg-primary/10 text-primary">
            <BrainCircuit className="size-5" aria-hidden="true" />
          </span>
          <div>
            <CardTitle className="text-base font-bold">Ledger Investigator</CardTitle>
            <p className="mt-1 text-sm text-muted-foreground">Review unusual patterns in completed ledger days.</p>
          </div>
        </div>
        <Button onClick={() => void runAnalysis()} disabled={loading} className="shrink-0">
          {loading ? <Loader2 className="mr-2 size-4 animate-spin" aria-hidden="true" /> : <Search className="mr-2 size-4" aria-hidden="true" />}
          {loading ? "Analysing…" : analysis ? "Analyse again" : "Analyse closed days"}
        </Button>
      </CardHeader>

      <CardContent className="space-y-5 px-5 py-5">
        <p role="status" className="sr-only">{loading ? "Analysing closed ledger days." : analysis ? "Ledger analysis complete." : ""}</p>
        {error && <p role="alert" className="rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-sm text-destructive">{error}</p>}

        {!analysis && !loading && !error && (
          <p className="text-sm text-muted-foreground">The analysis is read-only and uses closed days for this store. No ledger values are changed.</p>
        )}

        {analysis && (
          <>
            <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
              <span>{analysis.analysis_window.analyzed_closed_days} closed {analysis.analysis_window.analyzed_closed_days === 1 ? "day" : "days"} assessed</span>
              <span>{analysis.analysis_window.included_closed_days} of {analysis.analysis_window.available_closed_days} closed days included</span>
              <span>{analysis.findings.length} {analysis.findings.length === 1 ? "finding" : "findings"}</span>
              <span>Updated {new Date(analysis.analyzed_at).toLocaleString()}</span>
            </div>
            <p className="text-xs text-muted-foreground">
              Findings window: {analysis.analysis_window.findings_start_date ?? "—"} to {analysis.analysis_window.findings_end_date ?? "—"}.
              {analysis.analysis_window.history_start_date && analysis.analysis_window.history_end_date && ` Historical context: ${analysis.analysis_window.history_start_date} to ${analysis.analysis_window.history_end_date}.`}
            </p>
            {analysis.analysis_window.truncated && (
              <p role="status" className="rounded-lg border border-amber-500/30 bg-amber-500/5 p-3 text-sm text-muted-foreground">
                The request included {analysis.analysis_window.included_observations} of {analysis.analysis_window.available_observations_in_history_window} product-day observations in the recent history window, with a limit of {analysis.analysis_window.maximum_observations}. Older days or rows were excluded; the included date range is shown above.
              </p>
            )}
            {analysis.analysis_window.limit_exceeded && (
              <p role="alert" className="rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-sm text-destructive">
                No complete-day analysis was run because the most recent closed day exceeds the observation limit.
              </p>
            )}

            <section aria-label="AI provider status" className="rounded-lg bg-muted/50 p-4">
              <h3 className="flex items-center gap-2 text-sm font-semibold text-foreground"><BrainCircuit className="size-4 text-primary" aria-hidden="true" />AI provider status</h3>
              <p className="mt-2 text-xs text-muted-foreground">
                {analysis.ai_provider_configured ? "Provider configured" : "Provider not configured"} · {analysis.ai_provider_contacted ? "Provider contacted" : "Provider not contacted"}
              </p>
              <p className="mt-2 text-sm text-muted-foreground">
                {analysis.ai_explanation_status === "available" && "Findings and evidence are calculated by the backend. The provider selected approved categories; any hypothesis or check wording below is backend controlled."}
                {analysis.ai_explanation_status === "not_configured" && "Deterministic findings are shown. AI is not configured, so no AI category selection was made."}
                {analysis.ai_explanation_status === "not_contacted" && (analysis.ai_provider_configured ? "No provider request was made because there were no findings to interpret." : "No provider request was made because AI is not configured.")}
                {analysis.ai_explanation_status === "unavailable" && "Deterministic findings remain available. The provider did not return valid approved categories, so no AI category selection is shown."}
              </p>
            </section>

            {analysis.findings.length === 0 ? (
              <p className="rounded-lg border border-border p-4 text-sm text-muted-foreground">
                {analysis.analysis_window.limit_exceeded ? "No findings are available because the latest closed day was not analyzed." : analysis.closed_days === 0 ? "No closed ledger days are available yet." : "No unusual patterns or data inconsistencies were identified in the available closed days."}
              </p>
            ) : (
              <div className="space-y-3">
                {analysis.findings.map((finding) => (
                  <article key={finding.id} className="rounded-lg border border-border p-4">
                    <div className="flex items-start gap-3">
                      <AlertTriangle className="mt-0.5 size-4 shrink-0 text-amber-600 dark:text-amber-400" aria-hidden="true" />
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                          <h3 className="font-semibold text-foreground">{findingLabels[finding.type] ?? "Ledger finding"}</h3>
                          <span className="text-sm text-muted-foreground">{finding.product} · {finding.date}</span>
                        </div>
                        <p className="mt-1 text-sm leading-6 text-muted-foreground">{finding.summary}</p>
                        <dl className="mt-3 grid grid-cols-2 gap-x-4 gap-y-2 text-sm sm:grid-cols-4">
                          <div><dt className="text-muted-foreground">Opening</dt><dd className="font-medium">{quantity(finding.evidence.opening)}</dd></div>
                          <div><dt className="text-muted-foreground">Receipts</dt><dd className="font-medium">{quantity(finding.evidence.receipts)}</dd></div>
                          <div><dt className="text-muted-foreground">Closing</dt><dd className="font-medium">{quantity(finding.evidence.closing ?? undefined)}</dd></div>
                          {finding.evidence.previous_closing !== undefined && <div><dt className="text-muted-foreground">Previous closing</dt><dd className="font-medium">{quantity(finding.evidence.previous_closing)}</dd></div>}
                          {finding.evidence.missing_closed_days !== undefined && <div><dt className="text-muted-foreground">Missing closed days</dt><dd className="font-medium">{quantity(finding.evidence.missing_closed_days)}</dd></div>}
                          {finding.evidence.inferred_reduction !== undefined && <div><dt className="text-muted-foreground">Inferred reduction</dt><dd className="font-medium">{quantity(finding.evidence.inferred_reduction)}</dd></div>}
                        </dl>
                        {finding.evidence.baseline_median !== undefined && (
                          <div className="mt-3 space-y-1 text-xs text-muted-foreground">
                            <p>Prior median {quantity(finding.evidence.baseline_median)} · MAD {quantity(finding.evidence.baseline_mad)} · threshold {quantity(finding.evidence.threshold)} · {finding.evidence.historical_observations} valid prior observations</p>
                            {finding.evidence.threshold_rule && <p>{finding.evidence.threshold_rule}</p>}
                          </div>
                        )}
                        {finding.possible_explanations && finding.possible_explanations.length > 0 && (
                          <div className="mt-3"><h4 className="text-sm font-medium">Possible explanations (hypotheses)</h4><ul className="mt-1 list-disc space-y-1 pl-5 text-sm text-muted-foreground">{finding.possible_explanations.map((item, index) => <li key={`${finding.id}-hypothesis-${index}`}>{item}</li>)}</ul></div>
                        )}
                        {finding.recommended_next_actions && finding.recommended_next_actions.length > 0 && (
                          <div className="mt-3"><h4 className="text-sm font-medium">Suggested checks</h4><ul className="mt-1 list-disc space-y-1 pl-5 text-sm text-muted-foreground">{finding.recommended_next_actions.map((item, index) => <li key={`${finding.id}-check-${index}`}>{item}</li>)}</ul></div>
                        )}
                        {finding.limitations && finding.limitations.length > 0 && <p className="mt-2 text-xs text-muted-foreground">Limitations: {finding.limitations.join(" ")}</p>}
                      </div>
                    </div>
                  </article>
                ))}
              </div>
            )}

            <section className="border-t border-border pt-4">
              <h3 className="text-sm font-semibold">Data limitations</h3>
              <ul className="mt-2 list-disc space-y-1 pl-5 text-sm leading-5 text-muted-foreground">
                {analysis.data_limitations.map((item, index) => <li key={`data-limit-${index}`}>{item}</li>)}
              </ul>
              <p className="mt-3 text-xs text-muted-foreground">A finding is a prompt to review records, not evidence of wrongdoing. Inferred stock reduction is not necessarily sales.</p>
            </section>
          </>
        )}
      </CardContent>
    </Card>
  )
}
