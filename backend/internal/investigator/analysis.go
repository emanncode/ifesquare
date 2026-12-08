package investigator

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/emanncode/ifesquare/backend/internal/db"
)

const (
	minimumHistory     = 7
	maxHistoryDays     = 365
	analysisWindowDays = 30
	maxObservationRows = 200_000
)

type Observation struct {
	Date      string `json:"date"`
	ProductID int64  `json:"product_id"`
	Product   string `json:"product"`
	Opening   int    `json:"opening"`
	Receipts  int    `json:"receipts"`
	Closing   *int   `json:"closing"`
	Archived  bool   `json:"-"`
}

type Dataset struct {
	Observations                   []Observation
	ClosedDates                    []string
	AvailableClosedDays            int
	AvailableCandidateObservations int
	IncludedObservations           int
	TruncatedByObservationLimit    bool
	ObservationLimitExceeded       bool
}

type dayObservationCount struct {
	date  string
	count int
}

type AnalysisWindow struct {
	HistoryStartDate      string `json:"history_start_date,omitempty"`
	HistoryEndDate        string `json:"history_end_date,omitempty"`
	FindingsStartDate     string `json:"findings_start_date,omitempty"`
	FindingsEndDate       string `json:"findings_end_date,omitempty"`
	AvailableClosedDays   int    `json:"available_closed_days"`
	IncludedClosedDays    int    `json:"included_closed_days"`
	AnalyzedClosedDays    int    `json:"analyzed_closed_days"`
	AvailableObservations int    `json:"available_observations_in_history_window"`
	IncludedObservations  int    `json:"included_observations"`
	MaximumObservations   int    `json:"maximum_observations"`
	LimitExceeded         bool   `json:"limit_exceeded"`
	Truncated             bool   `json:"truncated"`
}

type Evidence struct {
	Opening                int      `json:"opening"`
	Receipts               int      `json:"receipts"`
	Closing                *int     `json:"closing"`
	PreviousClosing        *int     `json:"previous_closing,omitempty"`
	MissingClosedDays      int      `json:"missing_closed_days,omitempty"`
	InferredReduction      *int     `json:"inferred_reduction,omitempty"`
	BaselineMedian         *float64 `json:"baseline_median,omitempty"`
	BaselineMAD            *float64 `json:"baseline_mad,omitempty"`
	HistoricalObservations int      `json:"historical_observations"`
	Threshold              *float64 `json:"threshold,omitempty"`
	ThresholdRule          string   `json:"threshold_rule,omitempty"`
}

type Finding struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Severity    string   `json:"severity"`
	Date        string   `json:"date"`
	ProductID   int64    `json:"product_id"`
	Product     string   `json:"product"`
	Summary     string   `json:"summary"`
	Evidence    Evidence `json:"evidence"`
	Hypotheses  []string `json:"possible_explanations,omitempty"`
	NextActions []string `json:"recommended_next_actions,omitempty"`
	Limitations []string `json:"limitations,omitempty"`
}

type Analysis struct {
	AnalyzedAt           time.Time      `json:"analyzed_at"`
	ClosedDays           int            `json:"closed_days"`
	Window               AnalysisWindow `json:"analysis_window"`
	Findings             []Finding      `json:"findings"`
	AIProviderConfigured bool           `json:"ai_provider_configured"`
	AIProviderContacted  bool           `json:"ai_provider_contacted"`
	AIExplanationStatus  string         `json:"ai_explanation_status"`
	DataLimitations      []string       `json:"data_limitations"`
}

func LoadObservations(ownerID int64) (Dataset, error) {
	var dataset Dataset
	if err := db.DB.QueryRow("SELECT COUNT(*) FROM days WHERE user_id = ? AND closed_at IS NOT NULL", ownerID).Scan(&dataset.AvailableClosedDays); err != nil {
		return Dataset{}, err
	}

	dateRows, err := db.DB.Query(`
		SELECT d.date, COUNT(e.id)
		FROM days d
		LEFT JOIN entries e ON e.user_id = d.user_id AND e.day_date = d.date
		WHERE d.user_id = ? AND d.closed_at IS NOT NULL
		GROUP BY d.date
		ORDER BY d.date DESC
		LIMIT ?
	`, ownerID, maxHistoryDays)
	if err != nil {
		return Dataset{}, err
	}
	candidateDays := make([]dayObservationCount, 0, maxHistoryDays)
	for dateRows.Next() {
		var day dayObservationCount
		if err := dateRows.Scan(&day.date, &day.count); err != nil {
			dateRows.Close()
			return Dataset{}, err
		}
		candidateDays = append(candidateDays, day)
		dataset.AvailableCandidateObservations += day.count
	}
	if err := dateRows.Err(); err != nil {
		dateRows.Close()
		return Dataset{}, err
	}
	if err := dateRows.Close(); err != nil {
		return Dataset{}, err
	}
	dataset.ClosedDates, dataset.IncludedObservations, dataset.TruncatedByObservationLimit, dataset.ObservationLimitExceeded = selectHistoryDays(candidateDays)
	for left, right := 0, len(dataset.ClosedDates)-1; left < right; left, right = left+1, right-1 {
		dataset.ClosedDates[left], dataset.ClosedDates[right] = dataset.ClosedDates[right], dataset.ClosedDates[left]
	}
	if dataset.ObservationLimitExceeded {
		dataset.Observations = make([]Observation, 0)
		return dataset, nil
	}
	if len(dataset.ClosedDates) == 0 {
		dataset.Observations = make([]Observation, 0)
		return dataset, nil
	}

	startDate := dataset.ClosedDates[0]
	endDate := dataset.ClosedDates[len(dataset.ClosedDates)-1]
	rows, err := db.DB.Query(`
		SELECT e.day_date, e.product_id, COALESCE(p.name, 'Archived product'),
		       e.opening, e.receipts, e.closing, CASE WHEN p.archived_at IS NULL THEN 0 ELSE 1 END
		FROM entries e
		JOIN days d ON d.user_id = e.user_id AND d.date = e.day_date
		LEFT JOIN products p ON p.id = e.product_id AND p.user_id = e.user_id
		WHERE e.user_id = ? AND d.closed_at IS NOT NULL AND d.date >= ? AND d.date <= ?
		ORDER BY e.day_date, e.product_id
	`, ownerID, startDate, endDate)
	if err != nil {
		return Dataset{}, err
	}
	defer rows.Close()

	dataset.Observations = make([]Observation, 0)
	for rows.Next() {
		var o Observation
		var closing sql.NullInt64
		var archived int
		if err := rows.Scan(&o.Date, &o.ProductID, &o.Product, &o.Opening, &o.Receipts, &closing, &archived); err != nil {
			return Dataset{}, err
		}
		if o.Product == "Archived product" {
			o.Product = fmt.Sprintf("Archived product #%d", o.ProductID)
		}
		if closing.Valid {
			value := int(closing.Int64)
			o.Closing = &value
		}
		o.Archived = archived != 0
		dataset.Observations = append(dataset.Observations, o)
	}
	if err := rows.Err(); err != nil {
		return Dataset{}, err
	}
	return dataset, nil
}

func selectHistoryDays(candidateDays []dayObservationCount) ([]string, int, bool, bool) {
	dates := make([]string, 0, len(candidateDays))
	includedObservations := 0
	for _, day := range candidateDays {
		if len(dates) == 0 && day.count > maxObservationRows {
			return nil, 0, false, true
		}
		if includedObservations+day.count > maxObservationRows {
			return dates, includedObservations, true, false
		}
		dates = append(dates, day.date)
		includedObservations += day.count
	}
	return dates, includedObservations, false, false
}

func Analyze(dataset Dataset) Analysis {
	dates := uniqueSortedDates(dataset.ClosedDates)
	analysisStart := len(dates) - analysisWindowDays
	if analysisStart < 0 {
		analysisStart = 0
	}
	analysisDates := dates[analysisStart:]
	truncated := dataset.AvailableClosedDays > len(dates) || dataset.TruncatedByObservationLimit || dataset.ObservationLimitExceeded
	window := AnalysisWindow{
		AvailableClosedDays:   dataset.AvailableClosedDays,
		IncludedClosedDays:    len(dates),
		AnalyzedClosedDays:    len(analysisDates),
		AvailableObservations: dataset.AvailableCandidateObservations,
		IncludedObservations:  dataset.IncludedObservations,
		MaximumObservations:   maxObservationRows,
		LimitExceeded:         dataset.ObservationLimitExceeded,
		Truncated:             truncated,
	}
	if len(dates) > 0 {
		window.HistoryStartDate = dates[0]
		window.HistoryEndDate = dates[len(dates)-1]
	}
	if len(analysisDates) > 0 {
		window.FindingsStartDate = analysisDates[0]
		window.FindingsEndDate = analysisDates[len(analysisDates)-1]
	}

	result := Analysis{
		AnalyzedAt:          time.Now().UTC(),
		ClosedDays:          len(analysisDates),
		Window:              window,
		Findings:            make([]Finding, 0),
		AIExplanationStatus: "not_contacted",
		DataLimitations: []string{
			"The ledger does not record whether a closing quantity was physically counted or auto-filled when the day was closed.",
			"Inferred stock reduction is opening plus receipts minus closing; it is not verified sales and may have other explanations.",
		},
	}
	if truncated {
		result.DataLimitations = append(result.DataLimitations, fmt.Sprintf("The request is bounded to at most %d recent closed business days and %d product-day observations; older dates or rows are excluded and shown in the analysis window.", maxHistoryDays, maxObservationRows))
	}
	if dataset.ObservationLimitExceeded {
		result.DataLimitations = append(result.DataLimitations, fmt.Sprintf("No findings were computed because the most recent closed day alone exceeds the %d product-day observation limit.", maxObservationRows))
		return result
	}
	if len(dates) > analysisWindowDays {
		result.DataLimitations = append(result.DataLimitations, fmt.Sprintf("Findings are reported for the most recent %d closed business days; earlier included days are used only as historical context and for continuity checks.", analysisWindowDays))
	}

	dateIndex := make(map[string]int, len(dates))
	for i, date := range dates {
		dateIndex[date] = i
	}
	targetDates := make(map[string]struct{}, len(analysisDates))
	for _, date := range analysisDates {
		targetDates[date] = struct{}{}
	}
	byProduct := make(map[int64][]Observation)
	for _, o := range dataset.Observations {
		if _, eligible := dateIndex[o.Date]; eligible {
			byProduct[o.ProductID] = append(byProduct[o.ProductID], o)
		}
	}
	productIDs := make([]int64, 0, len(byProduct))
	for id := range byProduct {
		productIDs = append(productIDs, id)
	}
	sort.Slice(productIDs, func(i, j int) bool { return productIDs[i] < productIDs[j] })

	for _, productID := range productIDs {
		items := byProduct[productID]
		sort.Slice(items, func(i, j int) bool { return items[i].Date < items[j].Date })
		latestTargetDate := ""
		if len(analysisDates) > 0 {
			latestTargetDate = analysisDates[len(analysisDates)-1]
		}
		analyzeContinuity(&result, items, dateIndex, targetDates, latestTargetDate, truncated)

		priorReduction := make([]int, 0, len(items))
		priorReceipts := make([]int, 0, len(items))
		statisticsScratch := make([]float64, len(items))
		for i, o := range items {
			reduction, valid := inferredReduction(o)
			if _, inWindow := targetDates[o.Date]; inWindow {
				if o.Closing == nil {
					result.Findings = append(result.Findings, invalidFinding(o, "missing_closing", "Closed-day record has no closing quantity."))
				} else if !valid {
					result.Findings = append(result.Findings, Finding{
						ID: fmt.Sprintf("arithmetic-%d-%s", o.ProductID, o.Date), Type: "invalid_arithmetic", Severity: "review",
						Date: o.Date, ProductID: o.ProductID, Product: o.Product,
						Summary:  fmt.Sprintf("Stock arithmetic contains an invalid quantity (inferred reduction: %d).", reduction),
						Evidence: Evidence{Opening: o.Opening, Receipts: o.Receipts, Closing: o.Closing, InferredReduction: intPointer(reduction)},
					})
				} else if len(priorReduction) < minimumHistory {
					if i == len(items)-1 {
						result.Findings = append(result.Findings, Finding{
							ID: fmt.Sprintf("history-%d-%s", o.ProductID, o.Date), Type: "insufficient_history", Severity: "info",
							Date: o.Date, ProductID: o.ProductID, Product: o.Product,
							Summary:  fmt.Sprintf("Only %d valid prior observations are available; at least %d are required for a statistical comparison.", len(priorReduction), minimumHistory),
							Evidence: Evidence{Opening: o.Opening, Receipts: o.Receipts, Closing: o.Closing, InferredReduction: intPointer(reduction), HistoricalObservations: len(priorReduction)},
						})
					}
				} else {
					addStatisticalFindings(&result, o, reduction, priorReduction, priorReceipts, statisticsScratch)
				}
			}
			if valid {
				priorReduction = append(priorReduction, reduction)
				priorReceipts = append(priorReceipts, o.Receipts)
			}
		}
	}

	sort.Slice(result.Findings, func(i, j int) bool {
		if result.Findings[i].Date != result.Findings[j].Date {
			return result.Findings[i].Date > result.Findings[j].Date
		}
		if result.Findings[i].Product != result.Findings[j].Product {
			return result.Findings[i].Product < result.Findings[j].Product
		}
		return result.Findings[i].Type < result.Findings[j].Type
	})
	return result
}

func analyzeContinuity(result *Analysis, items []Observation, dateIndex map[string]int, targetDates map[string]struct{}, latestTargetDate string, truncated bool) {
	latestTargetIndex := -1
	for date := range targetDates {
		if index, ok := dateIndex[date]; ok && index > latestTargetIndex {
			latestTargetIndex = index
		}
	}
	for i := range items {
		current := items[i]
		if _, target := targetDates[current.Date]; !target {
			continue
		}
		currentIndex, known := dateIndex[current.Date]
		if !known {
			continue
		}
		if i == 0 {
			if currentIndex > 0 {
				result.Findings = append(result.Findings, continuityStartUnavailable(current, currentIndex, lifecycleGapLimitation(current.Archived)))
			} else if truncated {
				result.Findings = append(result.Findings, continuityUnavailable(current, 0, nil, "Continuity before the oldest included day cannot be checked because earlier closed-day history was truncated."))
			}
			continue
		}
		previous := items[i-1]
		previousIndex, known := dateIndex[previous.Date]
		if !known || currentIndex <= previousIndex {
			continue
		}
		missingDays := currentIndex - previousIndex - 1
		if missingDays > 0 {
			result.Findings = append(result.Findings, continuityUnavailable(current, missingDays, previous.Closing, lifecycleGapLimitation(current.Archived)))
			continue
		}
		if currentIndex-previousIndex != 1 {
			continue
		}
		if previous.Closing == nil {
			result.Findings = append(result.Findings, continuityUnavailable(current, 0, nil, "The previous closed-day entry has no closing quantity, so continuity cannot be checked."))
			continue
		}
		if current.Opening != *previous.Closing {
			result.Findings = append(result.Findings, Finding{
				ID: fmt.Sprintf("continuity-%d-%s", current.ProductID, current.Date), Type: "opening_mismatch", Severity: "review",
				Date: current.Date, ProductID: current.ProductID, Product: current.Product,
				Summary:  fmt.Sprintf("Opening stock (%d) differs from the previous consecutive closed-day closing quantity (%d).", current.Opening, *previous.Closing),
				Evidence: Evidence{Opening: current.Opening, Closing: current.Closing, PreviousClosing: previous.Closing},
			})
		}
	}
	if len(items) == 0 || latestTargetIndex < 0 {
		return
	}
	last := items[len(items)-1]
	lastIndex, known := dateIndex[last.Date]
	if known && lastIndex < latestTargetIndex {
		missingProductDays := latestTargetIndex - lastIndex
		result.Findings = append(result.Findings, trailingContinuityUnavailable(
			Observation{Date: latestTargetDate, ProductID: last.ProductID, Product: last.Product},
			missingProductDays,
			lifecycleGapLimitation(last.Archived),
		))
	}
}

func trailingContinuityUnavailable(o Observation, missingDays int, limitation string) Finding {
	return Finding{
		ID: fmt.Sprintf("continuity-unavailable-%d-%s", o.ProductID, o.Date), Type: "continuity_unavailable", Severity: "info",
		Date: o.Date, ProductID: o.ProductID, Product: o.Product,
		Summary:     "No product-day record is present in one or more later analyzed closed days; continuity cannot be checked.",
		Evidence:    Evidence{MissingClosedDays: missingDays},
		Limitations: []string{limitation},
	}
}

func continuityStartUnavailable(o Observation, missingDays int, limitation string) Finding {
	return Finding{
		ID: fmt.Sprintf("continuity-unavailable-%d-%s", o.ProductID, o.Date), Type: "continuity_unavailable", Severity: "info",
		Date: o.Date, ProductID: o.ProductID, Product: o.Product,
		Summary:     "No earlier product-day entry is available to establish continuity.",
		Evidence:    Evidence{Opening: o.Opening, Closing: o.Closing, MissingClosedDays: missingDays},
		Limitations: []string{limitation},
	}
}

func lifecycleGapLimitation(currentlyArchived bool) string {
	if currentlyArchived {
		return "The product is currently archived. The stored archive state does not preserve its full activity or restoration history, so the missing-day continuity cannot be established."
	}
	return "The schema does not retain archive and restoration history, so it cannot establish whether the product was expected to have an entry on each missing closed day."
}

func continuityUnavailable(o Observation, missingDays int, previousClosing *int, limitation string) Finding {
	summary := "Product-day records are missing between observed closed days; continuity cannot be checked across this gap."
	if missingDays == 0 {
		summary = "Continuity cannot be checked because a consecutive closed-day comparison is unavailable."
	}
	return Finding{
		ID: fmt.Sprintf("continuity-unavailable-%d-%s", o.ProductID, o.Date), Type: "continuity_unavailable", Severity: "info",
		Date: o.Date, ProductID: o.ProductID, Product: o.Product, Summary: summary,
		Evidence:    Evidence{Opening: o.Opening, Closing: o.Closing, PreviousClosing: previousClosing, MissingClosedDays: missingDays},
		Limitations: []string{limitation},
	}
}

func addStatisticalFindings(result *Analysis, o Observation, reduction int, priorReduction, priorReceipts []int, scratch []float64) {
	medianReduction, madReduction := medianMAD(priorReduction, scratch)
	threshold := medianReduction + 3*1.4826*madReduction
	if float64(reduction) > threshold {
		result.Findings = append(result.Findings, Finding{
			ID: fmt.Sprintf("reduction-%d-%s", o.ProductID, o.Date), Type: "unusual_reduction", Severity: "review",
			Date: o.Date, ProductID: o.ProductID, Product: o.Product,
			Summary:  fmt.Sprintf("Inferred stock reduction was %d; the prior median was %.1f across %d valid days.", reduction, medianReduction, len(priorReduction)),
			Evidence: Evidence{Opening: o.Opening, Receipts: o.Receipts, Closing: o.Closing, InferredReduction: intPointer(reduction), BaselineMedian: floatPointer(medianReduction), BaselineMAD: floatPointer(madReduction), HistoricalObservations: len(priorReduction), Threshold: floatPointer(threshold), ThresholdRule: "Flag when inferred reduction is greater than median + 3 × 1.4826 × MAD."},
		})
	}
	receiptMedian, receiptMAD := medianMAD(priorReceipts, scratch)
	receiptThreshold := 3 * 1.4826 * receiptMAD
	if math.Abs(float64(o.Receipts)-receiptMedian) > receiptThreshold {
		result.Findings = append(result.Findings, Finding{
			ID: fmt.Sprintf("receipts-%d-%s", o.ProductID, o.Date), Type: "unusual_receipts", Severity: "review",
			Date: o.Date, ProductID: o.ProductID, Product: o.Product,
			Summary:  fmt.Sprintf("Receipts were %d; the prior median was %.1f across %d valid days.", o.Receipts, receiptMedian, len(priorReceipts)),
			Evidence: Evidence{Opening: o.Opening, Receipts: o.Receipts, Closing: o.Closing, HistoricalObservations: len(priorReceipts), BaselineMedian: floatPointer(receiptMedian), BaselineMAD: floatPointer(receiptMAD), Threshold: floatPointer(receiptThreshold), ThresholdRule: "Flag when the absolute receipts deviation exceeds 3 × 1.4826 × MAD."},
		})
	}
}

func medianMAD(values []int, scratch []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 0
	}
	for i, value := range values {
		scratch[i] = float64(value)
	}
	medianScratch := scratch[:len(values)]
	sort.Float64s(medianScratch)
	center := sortedMedian(medianScratch)
	for i, value := range values {
		medianScratch[i] = math.Abs(float64(value) - center)
	}
	sort.Float64s(medianScratch)
	return center, sortedMedian(medianScratch)
}

func sortedMedian(sorted []float64) float64 {
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}

func inferredReduction(o Observation) (int, bool) {
	if o.Closing == nil {
		return 0, false
	}
	reduction := o.Opening + o.Receipts - *o.Closing
	valid := o.Opening >= 0 && o.Receipts >= 0 && *o.Closing >= 0 && reduction >= 0
	return reduction, valid
}

func invalidFinding(o Observation, kind, summary string) Finding {
	return Finding{ID: fmt.Sprintf("%s-%d-%s", kind, o.ProductID, o.Date), Type: kind, Severity: "review", Date: o.Date, ProductID: o.ProductID, Product: o.Product, Summary: summary, Evidence: Evidence{Opening: o.Opening, Receipts: o.Receipts, Closing: o.Closing}}
}

func uniqueSortedDates(dates []string) []string {
	sorted := append([]string(nil), dates...)
	sort.Strings(sorted)
	unique := sorted[:0]
	for _, date := range sorted {
		if len(unique) == 0 || unique[len(unique)-1] != date {
			unique = append(unique, date)
		}
	}
	return unique
}

func medianInt(values []int) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := make([]float64, len(values))
	for i, value := range values {
		sorted[i] = float64(value)
	}
	return median(sorted)
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}

func deviations(values []int) []float64 {
	m := medianInt(values)
	out := make([]float64, len(values))
	for i, value := range values {
		out[i] = math.Abs(float64(value) - m)
	}
	return out
}

func intPointer(value int) *int           { return &value }
func floatPointer(value float64) *float64 { return &value }

func AnalyzeOwner(ownerID int64) (Analysis, error) {
	dataset, err := LoadObservations(ownerID)
	if err != nil {
		return Analysis{}, err
	}
	return Analyze(dataset), nil
}
