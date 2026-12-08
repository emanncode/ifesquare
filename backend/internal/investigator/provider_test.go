package investigator

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestProviderRetries429AndReturnsValidatedCategories(t *testing.T) {
	var requests atomic.Int32
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-secret" {
			t.Errorf("unexpected authorization header %q", got)
		}
		response := &http.Response{Header: make(http.Header), Request: r}
		if requests.Add(1) == 1 {
			response.StatusCode = http.StatusTooManyRequests
			response.Header.Set("Retry-After", "0.001")
			response.Body = io.NopCloser(strings.NewReader(""))
			return response, nil
		}
		response.StatusCode = http.StatusOK
		response.Body = io.NopCloser(strings.NewReader(chatEnvelope(`{"findings":[{"finding_id":"known","hypothesis_categories":["count_variation"],"next_check_categories":["recount_and_compare"]}]}`)))
		return response, nil
	})
	provider := testProvider(transport)
	analysis := Analysis{Findings: []Finding{{ID: "known", Type: "unusual_reduction"}}}
	result, contacted, err := provider.Explain(context.Background(), analysis)
	if err != nil || !contacted {
		t.Fatal(err)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected one retry after provider rate limit, got %d requests", requests.Load())
	}
	if result.Findings[0].FindingID != "known" {
		t.Fatalf("unexpected validated finding ID: %#v", result.Findings)
	}
	if err := applyExplanationChoices(analysis.Findings, result); err != nil {
		t.Fatal(err)
	}
	if got := analysis.Findings[0].Hypotheses[0]; got != hypothesisTemplates[HypothesisCountVariation] {
		t.Fatalf("trusted response must use backend-owned wording, got %q", got)
	}
}

func TestProviderRetriesRetryable5xx(t *testing.T) {
	var requests atomic.Int32
	provider := testProvider(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		response := &http.Response{Header: make(http.Header), Request: r}
		if requests.Add(1) == 1 {
			response.StatusCode = http.StatusServiceUnavailable
			response.Body = io.NopCloser(strings.NewReader("service unavailable"))
			return response, nil
		}
		response.StatusCode = http.StatusOK
		response.Body = io.NopCloser(strings.NewReader(chatEnvelope(`{"findings":[{"finding_id":"known","hypothesis_categories":[],"next_check_categories":["continue_ledger"]}]}`)))
		return response, nil
	}))
	_, contacted, err := provider.Explain(context.Background(), Analysis{Findings: []Finding{{ID: "known", Type: "insufficient_history"}}})
	if err != nil || !contacted || requests.Load() != 2 {
		t.Fatalf("expected successful retry after 5xx; requests=%d err=%v", requests.Load(), err)
	}
}

func TestProviderExhaustsRetriesForRetryable5xx(t *testing.T) {
	var requests atomic.Int32
	provider := testProvider(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests.Add(1)
		return responseWithBody(r, http.StatusServiceUnavailable, "sensitive upstream message"), nil
	}))
	_, contacted, err := provider.Explain(context.Background(), Analysis{Findings: []Finding{{ID: "known", Type: "unusual_reduction"}}})
	if err == nil || !contacted || requests.Load() != 2 || strings.Contains(err.Error(), "sensitive upstream message") {
		t.Fatalf("retryable 5xx must exhaust bounded attempts without exposing response body; requests=%d contacted=%v err=%v", requests.Load(), contacted, err)
	}
}

func TestProviderNetworkFailureExhaustsBoundedRetriesWithoutLeakingError(t *testing.T) {
	var requests atomic.Int32
	provider := testProvider(roundTripFunc(func(*http.Request) (*http.Response, error) {
		requests.Add(1)
		return nil, errors.New("private transport detail")
	}))
	_, contacted, err := provider.Explain(context.Background(), Analysis{Findings: []Finding{{ID: "known", Type: "unusual_reduction"}}})
	if err == nil || !contacted || strings.Contains(err.Error(), "private transport detail") || requests.Load() != 2 {
		t.Fatalf("expected two sanitized network attempts; requests=%d err=%v", requests.Load(), err)
	}
}

func TestProviderTimeoutStopsRetry(t *testing.T) {
	var requests atomic.Int32
	provider := testProvider(roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests.Add(1)
		<-request.Context().Done()
		return nil, request.Context().Err()
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, contacted, err := provider.Explain(ctx, Analysis{Findings: []Finding{{ID: "known", Type: "unusual_reduction"}}})
	if err == nil || !contacted || requests.Load() != 1 {
		t.Fatalf("expected context timeout without retry; requests=%d err=%v", requests.Load(), err)
	}
}

func TestProviderInvalidURLWasNotContacted(t *testing.T) {
	provider := testProvider(roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid provider URL must not reach the transport")
		return nil, errors.New("unreachable")
	}))
	provider.URL = "file:///tmp/provider"
	_, contacted, err := provider.Explain(context.Background(), Analysis{Findings: []Finding{{ID: "known", Type: "unusual_reduction"}}})
	if err == nil || contacted {
		t.Fatalf("invalid configuration must remain configured-but-not-contacted: contacted=%v err=%v", contacted, err)
	}
}

func TestProviderRejectsMalformedEnvelopeAndStructuredContent(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
	}{
		{name: "malformed envelope", body: "not-json"},
		{name: "missing choices", body: `{"choices":[]}`},
		{name: "malformed content", body: chatEnvelope(`{"findings":[`)},
		{name: "trailing content", body: chatEnvelope(`{"findings":[]} {}`)},
	} {
		t.Run(test.name, func(t *testing.T) {
			provider := testProvider(roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return responseWithBody(r, http.StatusOK, test.body), nil
			}))
			_, contacted, err := provider.Explain(context.Background(), Analysis{Findings: []Finding{{ID: "known", Type: "unusual_reduction"}}})
			if err == nil || !contacted {
				t.Fatal("expected malformed provider data to be rejected")
			}
		})
	}
}

func TestParseExplanationRejectsNarrativeAndAccusationPayloads(t *testing.T) {
	attacks := []struct {
		name    string
		content string
	}{
		{name: "direct accusation", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":["count_variation"],"next_check_categories":["review_entry"],"explanation":"Your employee stole products."}]}`},
		{name: "indirect accusation", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":["count_variation"],"next_check_categories":["review_entry"],"summary":"An employee took stock without recording it."}]}`},
		{name: "spelled out quantity", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":["count_variation"],"next_check_categories":["review_entry"],"recommended_check":"Nine units are missing."}]}`},
		{name: "supplier blame", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":["count_variation"],"next_check_categories":["review_entry"],"possible_cause":"The supplier delivered less than stated."}]}`},
	}
	findings := []Finding{{ID: "expected", Type: "unusual_reduction"}}
	for _, attack := range attacks {
		t.Run(attack.name, func(t *testing.T) {
			if _, err := parseExplanation(attack.content, findings); err == nil {
				t.Fatal("unexpected free-form provider field was accepted")
			}
		})
	}
}

func TestParseExplanationRejectsUnknownCategoriesUnexpectedFieldsAndInvalidReferences(t *testing.T) {
	findings := []Finding{{ID: "expected", Type: "unusual_reduction"}}
	cases := []struct {
		name    string
		content string
	}{
		{name: "unknown hypothesis category", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":["employee_theft"],"next_check_categories":["review_entry"]}]}`},
		{name: "category unsupported for type", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":["receipt_timing"],"next_check_categories":["review_entry"]}]}`},
		{name: "unknown next check", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":[],"next_check_categories":["contact_supplier"]}]}`},
		{name: "unexpected top-level property", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":[],"next_check_categories":["review_entry"]}],"summary":"safe text"}`},
		{name: "invalid finding reference", content: `{"findings":[{"finding_id":"invented","hypothesis_categories":[],"next_check_categories":["review_entry"]}]}`},
		{name: "duplicate finding reference", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":[],"next_check_categories":["review_entry"]},{"finding_id":"expected","hypothesis_categories":[],"next_check_categories":["review_entry"]}]}`},
		{name: "incomplete finding reference", content: `{"findings":[]}`},
		{name: "unexpected nested property", content: `{"findings":[{"finding_id":"expected","hypothesis_categories":[],"next_check_categories":["review_entry"],"note":"employee took stock"}]}`},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseExplanation(test.content, findings); err == nil {
				t.Fatal("invalid provider choices should be rejected")
			}
		})
	}
}

func TestProviderSelectionDefaultsToGroqAndRequiresExplicitGemini(t *testing.T) {
	t.Setenv("INVESTIGATOR_AI_PROVIDER", "")
	t.Setenv("GROQ_API_KEY", "groq-test-key")
	t.Setenv("GROQ_MODEL", "groq-test-model")
	t.Setenv("GROQ_BASE_URL", "https://groq.invalid/v1/chat/completions")
	t.Setenv("GEMINI_API_KEY", "gemini-test-key")
	t.Setenv("GEMINI_MODEL", "gemini-test-model")
	t.Setenv("GEMINI_BASE_URL", "https://gemini.invalid/v1/chat/completions")
	provider, ok := ProviderFromEnv().(*OpenAICompatibleProvider)
	if !ok || provider.Key != "groq-test-key" || provider.Model != "groq-test-model" || provider.URL != "https://groq.invalid/v1/chat/completions" {
		t.Fatal("unset provider must select configured Groq adapter")
	}

	t.Setenv("INVESTIGATOR_AI_PROVIDER", "gemini")
	provider, ok = ProviderFromEnv().(*OpenAICompatibleProvider)
	if !ok || provider.Key != "gemini-test-key" || provider.Model != "gemini-test-model" || provider.URL != "https://gemini.invalid/v1/chat/completions" {
		t.Fatal("Gemini adapter must be selected only when explicitly requested")
	}
	t.Setenv("INVESTIGATOR_AI_PROVIDER", "unrecognized")
	if ProviderFromEnv() != nil {
		t.Fatal("unrecognized provider must not silently fall back")
	}
}

func TestUnsafeFreeFormCannotReachTrustedFindingResponse(t *testing.T) {
	findings := []Finding{{ID: "expected", Type: "unusual_reduction"}}
	unsafe := chatEnvelope(`{"findings":[{"finding_id":"expected","hypothesis_categories":["count_variation"],"next_check_categories":["review_entry"],"explanation":"An employee took stock."}]}`)
	provider := testProvider(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return responseWithBody(r, http.StatusOK, unsafe), nil
	}))
	choices, contacted, err := provider.Explain(context.Background(), Analysis{Findings: findings})
	if err == nil || !contacted {
		t.Fatal("free-form model narrative should be rejected")
	}
	trusted := append([]Finding(nil), findings...)
	if applyErr := applyExplanationChoices(trusted, choices); applyErr == nil {
		t.Fatal("rejected provider output must not be applied")
	}
	if len(trusted[0].Hypotheses) != 0 || len(trusted[0].NextActions) != 0 {
		t.Fatalf("unsafe provider text reached trusted response: %#v", trusted[0])
	}
}

func testProvider(transport http.RoundTripper) *OpenAICompatibleProvider {
	return &OpenAICompatibleProvider{
		URL: "https://provider.invalid", Key: "test-secret", Model: "test-model",
		Client: &http.Client{Timeout: time.Second, Transport: transport},
	}
}

func chatEnvelope(content string) string {
	encoded, _ := json.Marshal(content)
	return `{"choices":[{"message":{"content":` + string(encoded) + `}}]}`
}

func responseWithBody(request *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: request}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (roundTrip roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}
