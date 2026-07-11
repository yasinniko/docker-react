package handler

import (
	"encoding/json"
	"net/http"

	"github.com/bank/cms/services/margin-call-service/internal/domain/margin"
	"github.com/google/uuid"
)

// Handler exposes REST endpoints for the margin call service.
type Handler struct {
	engine *margin.Engine
}

// NewHandler creates an HTTP handler for margin operations.
func NewHandler(engine *margin.Engine) *Handler {
	return &Handler{engine: engine}
}

// RegisterRoutes mounts margin-call API routes on mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/margin/evaluate", h.Evaluate)
	mux.HandleFunc("POST /api/v1/margin/evaluate-batch", h.EvaluateBatch)
	mux.HandleFunc("GET /api/v1/margin/health", h.Health)
}

// EvaluateRequest triggers LTV evaluation for one agreement-loan pair.
type EvaluateRequest struct {
	AgreementID string `json:"agreement_id"`
	LoanID      string `json:"loan_id"`
}

// Evaluate runs the dynamic margin checker for a single portfolio.
func (h *Handler) Evaluate(w http.ResponseWriter, r *http.Request) {
	var req EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	agreementID, err := uuid.Parse(req.AgreementID)
	if err != nil {
		http.Error(w, "invalid agreement_id", http.StatusBadRequest)
		return
	}
	loanID, err := uuid.Parse(req.LoanID)
	if err != nil {
		http.Error(w, "invalid loan_id", http.StatusBadRequest)
		return
	}

	result, err := h.engine.EvaluatePortfolio(r.Context(), agreementID, loanID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"current_ltv_pct": result.Portfolio.CurrentLTVPct.String(),
		"margin_level":    result.NewLevel,
		"level_changed":   result.LevelChanged,
		"actions":         result.Actions,
	})
}

// EvaluateBatch runs margin checks across multiple portfolios (CRON / webhook trigger).
func (h *Handler) EvaluateBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Pairs []EvaluateRequest `json:"pairs"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pairs := make([]struct{ AgreementID, LoanID uuid.UUID }, len(req.Pairs))
	for i, p := range req.Pairs {
		aid, _ := uuid.Parse(p.AgreementID)
		lid, _ := uuid.Parse(p.LoanID)
		pairs[i] = struct{ AgreementID, LoanID uuid.UUID }{aid, lid}
	}

	results, err := h.engine.EvaluateCustomerPortfolios(r.Context(), pairs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"evaluated": len(results)})
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","service":"margin-call-service"}`))
}
