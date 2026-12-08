package investigator

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emanncode/ifesquare/backend/internal/db"
)

func TestAnalyzeUsesPriorMedianMADAndPreservesRawArithmetic(t *testing.T) {
	dates := dailyDates("2026-01-01", 9)
	observations := make([]Observation, 0, len(dates))
	for i := 0; i < 7; i++ {
		closing := 99
		observations = append(observations, Observation{Date: dates[i], ProductID: 7, Product: "Rice", Opening: 100, Closing: &closing})
	}
	closing := 90
	observations = append(observations, Observation{Date: dates[7], ProductID: 7, Product: "Rice", Opening: 99, Closing: &closing})
	negativeClosing := -2
	observations = append(observations, Observation{Date: dates[8], ProductID: 7, Product: "Rice", Opening: 5, Closing: &negativeClosing})

	analysis := Analyze(testDataset(observations, dates, len(dates)))
	var unusual, invalid *Finding
	for i := range analysis.Findings {
		finding := &analysis.Findings[i]
		if finding.Type == "unusual_reduction" && finding.Date == dates[7] {
			unusual = finding
		}
		if finding.Type == "invalid_arithmetic" && finding.Date == dates[8] {
			invalid = finding
		}
	}
	if unusual == nil {
		t.Fatal("expected the eighth observation to exceed its prior median/MAD baseline")
	}
	if unusual.Evidence.InferredReduction == nil || *unusual.Evidence.InferredReduction != 9 {
		t.Fatalf("raw inferred reduction should be 9, got %#v", unusual.Evidence.InferredReduction)
	}
	if unusual.Evidence.HistoricalObservations != 7 || unusual.Evidence.Threshold == nil || unusual.Evidence.ThresholdRule == "" {
		t.Fatalf("statistical finding should expose seven prior observations and its threshold: %#v", unusual.Evidence)
	}
	if invalid == nil || invalid.Evidence.InferredReduction == nil || *invalid.Evidence.InferredReduction != 7 {
		t.Fatalf("negative closing quantity should retain raw arithmetic, got %#v", invalid)
	}
	if len(analysis.DataLimitations) < 2 {
		t.Fatal("expected count provenance and stock-reduction limitations")
	}
}

func TestAnalyzeReportsInsufficientHistoryForSixButNotSevenPriorObservations(t *testing.T) {
	for _, priorCount := range []int{6, 7} {
		t.Run(string(rune('0'+priorCount)), func(t *testing.T) {
			dates := dailyDates("2026-02-01", priorCount+1)
			observations := make([]Observation, 0, len(dates))
			for _, date := range dates {
				closing := 4
				observations = append(observations, Observation{Date: date, ProductID: 1, Product: "Beans", Opening: 4, Closing: &closing})
			}
			analysis := Analyze(testDataset(observations, dates, len(dates)))
			found := false
			for _, finding := range analysis.Findings {
				if finding.Type == "insufficient_history" {
					found = true
					if finding.Evidence.HistoricalObservations != priorCount {
						t.Fatalf("expected %d prior observations, got %d", priorCount, finding.Evidence.HistoricalObservations)
					}
				}
			}
			if found != (priorCount == 6) {
				t.Fatalf("insufficient-history finding presence %v does not match prior count %d", found, priorCount)
			}
		})
	}
}

func TestAnalyzeZeroMADFlagsReceiptAndReductionDeviations(t *testing.T) {
	dates := dailyDates("2026-03-01", 8)
	observations := make([]Observation, 0, len(dates))
	for i := 0; i < 7; i++ {
		closing := 100
		observations = append(observations, Observation{Date: dates[i], ProductID: 3, Product: "Oil", Opening: 100, Closing: &closing})
	}
	closing := 100
	observations = append(observations, Observation{Date: dates[7], ProductID: 3, Product: "Oil", Opening: 100, Receipts: 1, Closing: &closing})

	analysis := Analyze(testDataset(observations, dates, len(dates)))
	foundReduction, foundReceipts := false, false
	for _, finding := range analysis.Findings {
		foundReduction = foundReduction || finding.Type == "unusual_reduction"
		foundReceipts = foundReceipts || finding.Type == "unusual_receipts"
	}
	if !foundReduction || !foundReceipts {
		t.Fatalf("zero-MAD deviation should be explicit under the current threshold rule; findings=%#v", analysis.Findings)
	}
}

func TestMedianAbsoluteDeviationRetainsHalfUnitDistances(t *testing.T) {
	got := median(deviations([]int{0, 1}))
	if math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("expected fractional MAD 0.5, got %v", got)
	}
}

func TestAnalyzeReportsNegativeQuantitiesAndMissingClosing(t *testing.T) {
	dates := dailyDates("2026-04-01", 3)
	negativeOpeningClosing := 4
	negativeReceiptsClosing := 4
	observations := []Observation{
		{Date: dates[0], ProductID: 4, Product: "Flour", Opening: -1, Closing: &negativeOpeningClosing},
		{Date: dates[1], ProductID: 4, Product: "Flour", Opening: 4, Receipts: -1, Closing: &negativeReceiptsClosing},
		{Date: dates[2], ProductID: 4, Product: "Flour", Opening: 4},
	}
	analysis := Analyze(testDataset(observations, dates, len(dates)))
	invalidCount, missingCount := 0, 0
	for _, finding := range analysis.Findings {
		if finding.Type == "invalid_arithmetic" {
			invalidCount++
		}
		if finding.Type == "missing_closing" {
			missingCount++
		}
	}
	if invalidCount != 2 || missingCount != 1 {
		t.Fatalf("expected two raw invalid-quantity findings and one missing closing, got %#v", analysis.Findings)
	}
}

func TestAnalyzeContinuityRequiresConsecutiveClosedDays(t *testing.T) {
	dates := dailyDates("2026-05-01", 6)
	closingOne, closingTwo, closingThree := 8, 8, 8
	observations := []Observation{
		{Date: dates[0], ProductID: 9, Product: "Tea", Opening: 10, Closing: &closingOne},
		{Date: dates[1], ProductID: 9, Product: "Tea", Opening: 7, Closing: &closingTwo},
		{Date: dates[2], ProductID: 9, Product: "Tea", Opening: 8, Closing: &closingThree},
		{Date: dates[5], ProductID: 9, Product: "Tea", Opening: 2, Closing: &closingThree, Archived: false},
	}
	analysis := Analyze(testDataset(observations, dates, len(dates)))
	var mismatch, unavailable *Finding
	for i := range analysis.Findings {
		finding := &analysis.Findings[i]
		if finding.Type == "opening_mismatch" && finding.Date == dates[1] {
			mismatch = finding
		}
		if finding.Type == "continuity_unavailable" && finding.Date == dates[5] {
			unavailable = finding
		}
	}
	if mismatch == nil || mismatch.Evidence.PreviousClosing == nil || *mismatch.Evidence.PreviousClosing != 8 {
		t.Fatalf("consecutive mismatch should cite the previous closed-day quantity: %#v", mismatch)
	}
	if unavailable == nil || unavailable.Evidence.MissingClosedDays != 2 {
		t.Fatalf("two intervening closed days should make continuity unavailable: %#v", unavailable)
	}
	for _, finding := range analysis.Findings {
		if finding.Type == "opening_mismatch" && finding.Date == dates[5] {
			t.Fatal("stale opening/closing values must not be compared across a gap")
		}
	}
	for _, finding := range analysis.Findings {
		if finding.Type == "opening_mismatch" && finding.Date == dates[2] {
			t.Fatal("matching consecutive records must not be reported as a mismatch")
		}
	}
}

func TestAnalyzeArchiveRestoreGapIsUnavailableNotMismatch(t *testing.T) {
	dates := dailyDates("2026-06-01", 3)
	closing := 10
	observations := []Observation{
		{Date: dates[0], ProductID: 12, Product: "Archived tea", Opening: 10, Closing: &closing, Archived: true},
		{Date: dates[2], ProductID: 12, Product: "Archived tea", Opening: 2, Closing: &closing, Archived: false},
	}
	analysis := Analyze(testDataset(observations, dates, len(dates)))
	for _, finding := range analysis.Findings {
		if finding.Type == "opening_mismatch" && finding.Date == dates[2] {
			t.Fatal("archive/restore gap must not be presented as a stock mismatch")
		}
		if finding.Type == "continuity_unavailable" && finding.Date == dates[2] {
			if len(finding.Limitations) == 0 || !strings.Contains(finding.Limitations[0], "archive and restoration history") {
				t.Fatalf("restoration gap should disclose unavailable lifecycle history, got %#v", finding.Limitations)
			}
			return
		}
	}
	t.Fatal("expected continuity-unavailable finding for a product-day gap")
}

func TestAnalyzeReportsUnavailableContinuityBeforeFirstProductEntry(t *testing.T) {
	dates := dailyDates("2026-06-10", 4)
	closing := 8
	observations := []Observation{{Date: dates[2], ProductID: 13, Product: "New product", Opening: 8, Closing: &closing}}
	analysis := Analyze(testDataset(observations, dates, len(dates)))
	for _, finding := range analysis.Findings {
		if finding.Type == "continuity_unavailable" && finding.Date == dates[2] {
			if finding.Evidence.MissingClosedDays != 2 || len(finding.Limitations) == 0 || !strings.Contains(finding.Limitations[0], "archive and restoration history") {
				t.Fatalf("leading product-day gap should disclose missing lifecycle evidence: %#v", finding)
			}
			return
		}
	}
	t.Fatal("expected unavailable continuity before first observed product-day record")
}

func TestAnalyzeReportsTrailingProductDayGapInFindingsWindow(t *testing.T) {
	dates := dailyDates("2026-06-20", 5)
	closing := 8
	observations := []Observation{{Date: dates[1], ProductID: 14, Product: "Archived beans", Opening: 10, Closing: &closing, Archived: true}}
	analysis := Analyze(testDataset(observations, dates, len(dates)))
	for _, finding := range analysis.Findings {
		if finding.Type == "continuity_unavailable" && finding.Date == dates[len(dates)-1] {
			if finding.Evidence.MissingClosedDays != 3 || len(finding.Limitations) == 0 || !strings.Contains(finding.Limitations[0], "currently archived") {
				t.Fatalf("trailing missing product-days and archive limitation should be explicit: %#v", finding)
			}
			return
		}
	}
	t.Fatal("expected a continuity limitation for missing product-day rows after the latest observation")
}

func TestAnalyzeWindowReportsHistoryLimitAndFindingsWindow(t *testing.T) {
	dates := dailyDates("2025-01-01", maxHistoryDays+35)
	dataset := testDataset(nil, dates[len(dates)-maxHistoryDays:], len(dates))
	dataset.AvailableCandidateObservations = 0
	analysis := Analyze(dataset)
	if analysis.Window.AvailableClosedDays != maxHistoryDays+35 || analysis.Window.IncludedClosedDays != maxHistoryDays || analysis.Window.AnalyzedClosedDays != analysisWindowDays || !analysis.Window.Truncated {
		t.Fatalf("expected explicit capped history and finding windows, got %#v", analysis.Window)
	}
	if len(analysis.DataLimitations) < 3 {
		t.Fatalf("truncation and analysis window must be disclosed: %#v", analysis.DataLimitations)
	}
}

func TestAnalyzeLargeDatasetLimitsTargetDays(t *testing.T) {
	const products = 100
	dates := dailyDates("2025-01-01", maxHistoryDays)
	observations := largeDataset(products, dates)
	analysis := Analyze(testDataset(observations, dates, len(dates)))
	if analysis.Window.AnalyzedClosedDays != analysisWindowDays || analysis.Window.IncludedClosedDays != maxHistoryDays {
		t.Fatalf("large analysis exceeded its declared window: %#v", analysis.Window)
	}
}

func TestAnalyzeReportsWhenLatestDayExceedsObservationLimit(t *testing.T) {
	dataset := Dataset{
		AvailableClosedDays:            2,
		AvailableCandidateObservations: maxObservationRows + 1,
		ObservationLimitExceeded:       true,
	}
	analysis := Analyze(dataset)
	if !analysis.Window.LimitExceeded || !analysis.Window.Truncated || analysis.Window.IncludedClosedDays != 0 || len(analysis.Findings) != 0 {
		t.Fatalf("an unprocessable latest day must be explicit, not partially analysed: %#v", analysis.Window)
	}
	if len(analysis.DataLimitations) < 3 {
		t.Fatalf("analysis limitation should explain that no findings were computed: %#v", analysis.DataLimitations)
	}
}

func TestSelectHistoryDaysKeepsCompleteDaysWithinObservationLimit(t *testing.T) {
	candidates := []dayObservationCount{
		{date: "2026-07-03", count: 100},
		{date: "2026-07-02", count: maxObservationRows - 100},
		{date: "2026-07-01", count: 1},
	}
	dates, included, truncated, limitExceeded := selectHistoryDays(candidates)
	if len(dates) != 2 || dates[0] != "2026-07-03" || dates[1] != "2026-07-02" || included != maxObservationRows || !truncated || limitExceeded {
		t.Fatalf("history cap must select a complete recent-day prefix: dates=%v included=%d truncated=%v exceeded=%v", dates, included, truncated, limitExceeded)
	}
	if dates, included, truncated, limitExceeded = selectHistoryDays([]dayObservationCount{{date: "2026-07-03", count: maxObservationRows + 1}}); len(dates) != 0 || included != 0 || truncated || !limitExceeded {
		t.Fatalf("a single unprocessable latest day must be explicit: dates=%v included=%d truncated=%v exceeded=%v", dates, included, truncated, limitExceeded)
	}
}

func BenchmarkAnalyzeLargeDataset(b *testing.B) {
	const products = 500
	dates := dailyDates("2025-01-01", maxHistoryDays)
	observations := largeDataset(products, dates)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Analyze(testDataset(observations, dates, len(dates)))
	}
}

func TestLoadObservationsIncludesOnlyOwnerClosedDaysAndArchivedHistory(t *testing.T) {
	if err := db.Init(filepath.Join(t.TempDir(), "investigator_test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	ownerID := insertAnalysisTestUser(t, "investigator-owner@test")
	otherOwnerID := insertAnalysisTestUser(t, "investigator-other@test")
	productID := insertAnalysisTestProduct(t, ownerID, "Archived rice")
	otherProductID := insertAnalysisTestProduct(t, otherOwnerID, "Other rice")
	if _, err := db.DB.Exec("UPDATE products SET archived_at = CURRENT_TIMESTAMP WHERE id = ?", productID); err != nil {
		t.Fatal(err)
	}
	_, err := db.DB.Exec("INSERT INTO days (user_id, date, closed_at) VALUES (?, '2026-01-01', CURRENT_TIMESTAMP), (?, '2026-01-02', NULL), (?, '2026-01-03', CURRENT_TIMESTAMP), (?, '2026-01-01', CURRENT_TIMESTAMP)", ownerID, ownerID, ownerID, otherOwnerID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.DB.Exec("INSERT INTO entries (user_id, day_date, product_id, opening, closing) VALUES (?, '2026-01-01', ?, 8, 6), (?, '2026-01-02', ?, 6, 5), (?, '2026-01-01', ?, 10, 7)", ownerID, productID, ownerID, productID, otherOwnerID, otherProductID)
	if err != nil {
		t.Fatal(err)
	}

	dataset, err := LoadObservations(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if dataset.AvailableClosedDays != 2 || len(dataset.ClosedDates) != 2 || len(dataset.Observations) != 1 {
		t.Fatalf("expected only owner's closed days/rows and the empty closed day, got %#v", dataset)
	}
	if dataset.Observations[0].Product != "Archived rice" || !dataset.Observations[0].Archived {
		t.Fatalf("archived product history should remain available with its state, got %#v", dataset.Observations[0])
	}
}

func insertAnalysisTestUser(t *testing.T, email string) int64 {
	t.Helper()
	result, err := db.DB.Exec("INSERT INTO users (email, password_hash, role, active) VALUES (?, 'hash', 'owner', 1)", email)
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func insertAnalysisTestProduct(t *testing.T, ownerID int64, name string) int64 {
	t.Helper()
	result, err := db.DB.Exec("INSERT INTO products (user_id, name, stock) VALUES (?, ?, 0)", ownerID, name)
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func dailyDates(start string, count int) []string {
	parsed, err := time.Parse("2006-01-02", start)
	if err != nil {
		panic(err)
	}
	dates := make([]string, count)
	for i := range dates {
		dates[i] = parsed.AddDate(0, 0, i).Format("2006-01-02")
	}
	return dates
}

func largeDataset(productCount int, dates []string) []Observation {
	observations := make([]Observation, 0, productCount*len(dates))
	for product := 0; product < productCount; product++ {
		for _, date := range dates {
			closing := 100
			observations = append(observations, Observation{Date: date, ProductID: int64(product + 1), Product: "Product", Opening: 100, Closing: &closing})
		}
	}
	return observations
}

func testDataset(observations []Observation, dates []string, availableClosedDays int) Dataset {
	return Dataset{
		Observations:                   observations,
		ClosedDates:                    dates,
		AvailableClosedDays:            availableClosedDays,
		AvailableCandidateObservations: len(observations),
		IncludedObservations:           len(observations),
	}
}
