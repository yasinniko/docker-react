package handler

import (
	"encoding/json"
	"net/http"
)

// Handler exposes REST endpoints for asset onboarding (multi-asset engine).
type Handler struct {
	// service AssetService — injected in production
}

// NewHandler creates the asset service HTTP handler.
func NewHandler() *Handler { return &Handler{} }

// RegisterRoutes mounts asset API routes.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/assets", h.OnboardAsset)
	mux.HandleFunc("GET /api/v1/assets/{id}", h.GetAsset)
	mux.HandleFunc("PATCH /api/v1/assets/{id}", h.UpdateAsset)
	mux.HandleFunc("GET /api/v1/assets", h.ListAssets)
	mux.HandleFunc("GET /api/v1/health", h.Health)
}

// OnboardAssetRequest supports all asset classes via flexible metadata.
type OnboardAssetRequest struct {
	AssetClass   string         `json:"asset_class"`
	CustomerID   string         `json:"customer_id"`
	CurrencyCode string         `json:"currency_code"`
	Description  string         `json:"description"`
	Metadata     map[string]any `json:"metadata"`
	BranchCode   string         `json:"branch_code"`
}

func (h *Handler) OnboardAsset(w http.ResponseWriter, r *http.Request) {
	var req OnboardAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Validate asset_class enum, persist collateral_asset, emit AssetCreated event
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "created", "asset_reference": "AST-PENDING"})
}

func (h *Handler) GetAsset(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "stub"})
}

func (h *Handler) UpdateAsset(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListAssets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}, "total": 0})
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","service":"asset-service"}`))
}
