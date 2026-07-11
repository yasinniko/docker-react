package handler

import (
	"encoding/json"
	"net/http"
)

// Handler exposes valuation and revaluation endpoints.
type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/valuations", h.SubmitValuation)
	mux.HandleFunc("POST /api/v1/valuations/webhook/{provider}", h.WebhookIngest)
	mux.HandleFunc("POST /api/v1/revaluation/jobs", h.TriggerRevaluationJob)
	mux.HandleFunc("GET /api/v1/assets/{id}/valuations", h.GetValuationHistory)
	mux.HandleFunc("GET /api/v1/health", h.Health)
}

func (h *Handler) SubmitValuation(w http.ResponseWriter, r *http.Request) {
	// Manual valuation by Valuator role; append valuation_event, update snapshot
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "recorded"})
}

func (h *Handler) WebhookIngest(w http.ResponseWriter, r *http.Request) {
	// Verify HMAC signature, idempotency key, process async
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) TriggerRevaluationJob(w http.ResponseWriter, r *http.Request) {
	// CRON-triggered batch revaluation for asset_class / provider
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]string{"job_status": "SCHEDULED"})
}

func (h *Handler) GetValuationHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"events": []any{}})
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","service":"valuation-service"}`))
}
