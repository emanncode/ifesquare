package investigator

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/emanncode/ifesquare/backend/internal/auth"
)

const requestLimit = 5
const requestWindow = time.Minute

const (
	AIStatusNotConfigured = "not_configured"
	AIStatusNotContacted  = "not_contacted"
	AIStatusUnavailable   = "unavailable"
	AIStatusAvailable     = "available"
)

var requestLimiter = struct {
	sync.Mutex
	requests map[int64][]time.Time
}{requests: make(map[int64][]time.Time)}

func AnalyzeHandler(w http.ResponseWriter, r *http.Request) {
	analyzeHandler(w, r, ProviderFromEnv)
}

func analyzeHandler(w http.ResponseWriter, r *http.Request, providerFactory func() Provider) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := r.Context().Value(auth.UserKey).(auth.User)
	if !ok || user.ID <= 0 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Your session is invalid. Please log in again."})
		return
	}
	if user.Role != "owner" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "You do not have permission to perform this action."})
		return
	}
	ownerID, ok := r.Context().Value(auth.ScopeIDKey).(int64)
	if !ok || ownerID <= 0 || ownerID != user.ID {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Your session is invalid. Please log in again."})
		return
	}
	if !allowRequest(ownerID, time.Now()) {
		w.Header().Set("Retry-After", "60")
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Analysis limit reached. Try again in a minute."})
		return
	}

	analysis, err := AnalyzeOwner(ownerID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Unable to analyse the closed ledger records."})
		return
	}
	provider := providerFactory()
	if provider == nil {
		analysis.AIExplanationStatus = AIStatusNotConfigured
	} else {
		analysis.AIProviderConfigured = true
		if len(analysis.Findings) == 0 {
			analysis.AIExplanationStatus = AIStatusNotContacted
		} else {
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			choices, contacted, explainErr := provider.Explain(ctx, analysis)
			cancel()
			analysis.AIProviderContacted = contacted
			if contacted && explainErr == nil && applyExplanationChoices(analysis.Findings, choices) == nil {
				analysis.AIExplanationStatus = AIStatusAvailable
			} else if !contacted {
				analysis.AIExplanationStatus = AIStatusNotContacted
			} else {
				analysis.AIExplanationStatus = AIStatusUnavailable
			}
		}
	}
	writeJSON(w, http.StatusOK, analysis)
}

func allowRequest(ownerID int64, now time.Time) bool {
	requestLimiter.Lock()
	defer requestLimiter.Unlock()

	cutoff := now.Add(-requestWindow)
	active := requestLimiter.requests[ownerID][:0]
	for _, requestedAt := range requestLimiter.requests[ownerID] {
		if requestedAt.After(cutoff) {
			active = append(active, requestedAt)
		}
	}
	if len(active) >= requestLimit {
		requestLimiter.requests[ownerID] = active
		return false
	}
	requestLimiter.requests[ownerID] = append(active, now)
	if len(requestLimiter.requests) > 1024 {
		for id, requests := range requestLimiter.requests {
			if len(requests) == 0 || !requests[len(requests)-1].After(cutoff) {
				delete(requestLimiter.requests, id)
			}
		}
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return // The response may already be committed; there is no safe second response.
	}
}
