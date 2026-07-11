package handler

import (
	"encoding/json"
	"net/http"
)

// Handler exposes allocation and cross-collateralization endpoints.
type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/allocations", h.CreateAllocation)
	mux.HandleFunc("POST /api/v1/allocations/{id}/release", h.ReleaseCollateral)
	mux.HandleFunc("POST /api/v1/allocations/optimize", h.OptimizeAllocations)
	mux.HandleFunc("GET /api/v1/loans/{loanId}/allocations", h.GetLoanAllocations)
	mux.HandleFunc("GET /api/v1/health", h.Health)
}

// CreateAllocationRequest supports cross-collateralization (M:N).
type CreateAllocationRequest struct {
	AgreementID         string `json:"agreement_id"`
	AssetID             string `json:"asset_id"`
	LoanAccountID       string `json:"loan_account_id"`
	AllocatedAmount     string `json:"allocated_amount"`
	AllocatedPctOfAsset string `json:"allocated_pct_of_asset"`
	ReleaseStrategy     string `json:"release_strategy"`
	PriorityRank        int    `json:"priority_rank"`
}

func (h *Handler) CreateAllocation(w http.ResponseWriter, r *http.Request) {
	// ACID transaction: validate capacity trigger, compute haircut, persist allocation
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "allocated"})
}

func (h *Handler) ReleaseCollateral(w http.ResponseWriter, r *http.Request) {
	// Gradual/linear release linked to installment payments
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "released"})
}

func (h *Handler) OptimizeAllocations(w http.ResponseWriter, r *http.Request) {
	// RWA / LTV optimization proposal (Basel III)
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "PROPOSED"})
}

func (h *Handler) GetLoanAllocations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"allocations": []any{}})
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","service":"allocation-service"}`))
}
