package handler

import (
	"encoding/json"
	"net/http"
)

// Handler exposes agreement lifecycle and digital signature endpoints.
type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/agreements", h.CreateAgreement)
	mux.HandleFunc("POST /api/v1/agreements/{id}/sign", h.SignAgreement)
	mux.HandleFunc("PATCH /api/v1/agreements/{id}/thresholds", h.UpdateThresholds)
	mux.HandleFunc("GET /api/v1/agreements/{id}", h.GetAgreement)
	mux.HandleFunc("GET /api/v1/health", h.Health)
}

// CreateAgreementRequest defines pledging terms and LTV thresholds.
type CreateAgreementRequest struct {
	CustomerID              string   `json:"customer_id"`
	CurrencyCode            string   `json:"currency_code"`
	MaxLTVPct               string   `json:"max_ltv_pct"`
	WarningLTVPct           string   `json:"warning_ltv_pct"`
	MarginCallLTVPct        string   `json:"margin_call_ltv_pct"`
	LiquidationLTVPct       string   `json:"liquidation_ltv_pct"`
	ReleaseStrategy         string   `json:"release_strategy"`
	ReleasePctPerInstallment string  `json:"release_pct_per_installment"`
	AssetIDs                []string `json:"asset_ids"`
}

func (h *Handler) CreateAgreement(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "draft"})
}

func (h *Handler) SignAgreement(w http.ResponseWriter, r *http.Request) {
	// Verify digital signature (RS256), store in digital_signature table
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ACTIVE"})
}

func (h *Handler) UpdateThresholds(w http.ResponseWriter, r *http.Request) {
	// Risk Manager only — update LTV thresholds with audit trail
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) GetAgreement(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "stub"})
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","service":"agreement-service"}`))
}
