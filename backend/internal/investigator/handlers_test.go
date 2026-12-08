package investigator

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emanncode/ifesquare/backend/internal/auth"
	"github.com/emanncode/ifesquare/backend/internal/db"
)

func TestAnalyzeHandlerRejectsMissingInvalidAndStaffAuthenticationContext(t *testing.T) {
	ownerID := int64(41)
	staffOwnerID := ownerID
	cases := []struct {
		name       string
		user       *auth.User
		scope      *int64
		wantStatus int
	}{
		{name: "missing user", wantStatus: http.StatusUnauthorized},
		{name: "invalid user id", user: &auth.User{ID: 0, Role: "owner"}, scope: &ownerID, wantStatus: http.StatusUnauthorized},
		{name: "missing scope", user: &auth.User{ID: ownerID, Role: "owner"}, wantStatus: http.StatusUnauthorized},
		{name: "mismatched scope", user: &auth.User{ID: ownerID, Role: "owner"}, scope: int64Pointer(42), wantStatus: http.StatusUnauthorized},
		{name: "staff owner scope", user: &auth.User{ID: 99, Role: "staff", OwnerID: &staffOwnerID}, scope: &staffOwnerID, wantStatus: http.StatusForbidden},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/investigator/analyze", nil)
			ctx := request.Context()
			if test.user != nil {
				ctx = context.WithValue(ctx, auth.UserKey, *test.user)
			}
			if test.scope != nil {
				ctx = context.WithValue(ctx, auth.ScopeIDKey, *test.scope)
			}
			request = request.WithContext(ctx)
			response := httptest.NewRecorder()
			analyzeHandler(response, request, func() Provider { return nil })
			if response.Code != test.wantStatus {
				t.Fatalf("expected status %d, got %d", test.wantStatus, response.Code)
			}
			if response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("authorization failures must not be cached")
			}
		})
	}
}

func TestAnalyzeHandlerFallsBackToDeterministicFindingsOnInvalidProviderChoices(t *testing.T) {
	if err := db.Init(filepath.Join(t.TempDir(), "handler_fallback_test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	ownerID := insertAnalysisTestUser(t, "handler-owner@test")
	productID := insertAnalysisTestProduct(t, ownerID, "Rice")
	dates := dailyDates("2026-01-01", 8)
	for i, date := range dates {
		opening := 100 - i
		reduction := 1
		if i == len(dates)-1 {
			reduction = 9
		}
		closing := opening - reduction
		if _, err := db.DB.Exec("INSERT INTO days (user_id, date, closed_at) VALUES (?, ?, CURRENT_TIMESTAMP)", ownerID, date); err != nil {
			t.Fatal(err)
		}
		if _, err := db.DB.Exec("INSERT INTO entries (user_id, day_date, product_id, opening, closing) VALUES (?, ?, ?, ?, ?)", ownerID, date, productID, opening, closing); err != nil {
			t.Fatal(err)
		}
	}

	request := httptest.NewRequest(http.MethodPost, "/api/investigator/analyze", nil)
	ctx := context.WithValue(request.Context(), auth.UserKey, auth.User{ID: ownerID, Role: "owner"})
	ctx = context.WithValue(ctx, auth.ScopeIDKey, ownerID)
	request = request.WithContext(ctx)
	response := httptest.NewRecorder()
	provider := providerFunc(func(_ context.Context, analysis Analysis) (explanationResponse, bool, error) {
		choices := make([]FindingChoices, 0, len(analysis.Findings))
		for _, finding := range analysis.Findings {
			choices = append(choices, FindingChoices{
				FindingID:            finding.ID,
				HypothesisCategories: []HypothesisCategory{HypothesisCategory("employee_blame")},
				NextCheckCategories:  []NextCheckCategory{CheckReviewEntry},
			})
		}
		return explanationResponse{Findings: choices}, true, nil
	})
	analyzeHandler(response, request, func() Provider { return provider })
	if response.Code != http.StatusOK {
		t.Fatalf("expected deterministic success response, got %d: %s", response.Code, response.Body.String())
	}
	var result Analysis
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.AIProviderConfigured || !result.AIProviderContacted || result.AIExplanationStatus != AIStatusUnavailable {
		t.Fatalf("invalid AI choices must be rejected with accurate status: %#v", result)
	}
	found := false
	for _, finding := range result.Findings {
		if finding.Type == "unusual_reduction" {
			found = true
			if len(finding.Hypotheses) != 0 || len(finding.NextActions) != 0 {
				t.Fatalf("invalid model choices reached the trusted response: %#v", finding)
			}
		}
	}
	if !found {
		t.Fatal("provider failure should preserve deterministic findings")
	}
	if strings.Contains(response.Body.String(), "employee_blame") || strings.Contains(response.Body.String(), "An employee") {
		t.Fatal("provider-controlled narrative or category leaked into the trusted response")
	}
}

func TestAnalyzeHandlerDoesNotClaimProviderContactOrInterpretationWithoutRequest(t *testing.T) {
	if err := db.Init(filepath.Join(t.TempDir(), "handler_no_findings_test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	ownerID := insertAnalysisTestUser(t, "handler-empty-owner@test")
	request := httptest.NewRequest(http.MethodPost, "/api/investigator/analyze", nil)
	ctx := context.WithValue(request.Context(), auth.UserKey, auth.User{ID: ownerID, Role: "owner"})
	ctx = context.WithValue(ctx, auth.ScopeIDKey, ownerID)
	request = request.WithContext(ctx)
	response := httptest.NewRecorder()
	providerCalled := false
	provider := providerFunc(func(context.Context, Analysis) (explanationResponse, bool, error) {
		providerCalled = true
		return explanationResponse{}, true, nil
	})
	analyzeHandler(response, request, func() Provider { return provider })
	if response.Code != http.StatusOK {
		t.Fatalf("expected deterministic empty analysis, got %d: %s", response.Code, response.Body.String())
	}
	var result Analysis
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if providerCalled || !result.AIProviderConfigured || result.AIProviderContacted || result.AIExplanationStatus != AIStatusNotContacted {
		t.Fatalf("empty findings must not trigger or claim an AI request: called=%v result=%#v", providerCalled, result)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("empty ledger unexpectedly produced an interpretation: %#v", result.Findings)
	}
}

func TestAllowRequestLimitsFivePerOwnerAndExpiresTheWindow(t *testing.T) {
	requestLimiter.Lock()
	previous := requestLimiter.requests
	requestLimiter.requests = make(map[int64][]time.Time)
	requestLimiter.Unlock()
	t.Cleanup(func() {
		requestLimiter.Lock()
		requestLimiter.requests = previous
		requestLimiter.Unlock()
	})

	start := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	for attempt := 0; attempt < requestLimit; attempt++ {
		if !allowRequest(20, start.Add(time.Duration(attempt)*time.Second)) {
			t.Fatalf("request %d should be allowed", attempt+1)
		}
	}
	if allowRequest(20, start.Add(10*time.Second)) {
		t.Fatal("sixth request in one minute should be rejected")
	}
	if !allowRequest(21, start.Add(10*time.Second)) {
		t.Fatal("limiter should be scoped per owner")
	}
	if !allowRequest(20, start.Add(requestWindow+time.Second)) {
		t.Fatal("request should be allowed after the rate-limit window expires")
	}
}

type providerFunc func(context.Context, Analysis) (explanationResponse, bool, error)

func (provider providerFunc) Explain(ctx context.Context, analysis Analysis) (explanationResponse, bool, error) {
	return provider(ctx, analysis)
}

func int64Pointer(value int64) *int64 { return &value }
