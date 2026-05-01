package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"dream11-inference/internal/causal"
	"dream11-inference/internal/domain"
	"dream11-inference/internal/events"
	"dream11-inference/internal/flags"
	"dream11-inference/internal/warehouse"
)

type Config struct {
	StartedAt time.Time
}

type Server struct {
	config    Config
	bus       *events.Bus
	store     *warehouse.Store
	flags     *flags.Service
	payments  *domain.PaymentService
	games     *domain.GameService
	causal    *causal.Service
	ingestion *warehouse.Ingestion
}

func NewServer(config Config) *Server {
	bus := events.NewBus()
	store := warehouse.NewStore()
	flagService := flags.NewService(bus)
	payments := domain.NewPaymentService(flagService, bus)
	games := domain.NewGameService(flagService, bus)
	ingestion := warehouse.NewIngestion(bus, store)
	causalService := causal.NewService(store)

	flagService.Seed()

	return &Server{
		config:    config,
		bus:       bus,
		store:     store,
		flags:     flagService,
		payments:  payments,
		games:     games,
		causal:    causalService,
		ingestion: ingestion,
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /v1/events", s.events)
	mux.HandleFunc("GET /v1/features", s.features)
	mux.HandleFunc("POST /v1/flags/evaluate", s.evaluateFlag)
	mux.HandleFunc("GET /v1/flags/", s.getFlag)
	mux.HandleFunc("POST /api/payment/deposit", s.deposit)
	mux.HandleFunc("POST /api/game/join-contest", s.joinContest)
	mux.HandleFunc("POST /v1/causal/jobs", s.createCausalJob)
	mux.HandleFunc("GET /v1/causal/jobs/", s.getCausalJob)
	mux.HandleFunc("POST /v1/demo/seed", s.seedDemo)

	return withJSON(mux)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"started_at": s.config.StartedAt,
		"events":     s.store.Count(),
	})
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Events())
}

func (s *Server) features(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Features())
}

func (s *Server) evaluateFlag(w http.ResponseWriter, r *http.Request) {
	var req flags.EvaluationRequest
	if decode(w, r, &req) {
		resp, err := s.flags.Evaluate(r.Context(), req)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func (s *Server) getFlag(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/v1/flags/")
	flag, ok := s.flags.Get(key)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "flag not found"})
		return
	}
	writeJSON(w, http.StatusOK, flag)
}

func (s *Server) deposit(w http.ResponseWriter, r *http.Request) {
	var req domain.DepositRequest
	if decode(w, r, &req) {
		resp, err := s.payments.Deposit(r.Context(), req)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func (s *Server) joinContest(w http.ResponseWriter, r *http.Request) {
	var req domain.JoinContestRequest
	if decode(w, r, &req) {
		resp, err := s.games.JoinContest(r.Context(), req)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func (s *Server) createCausalJob(w http.ResponseWriter, r *http.Request) {
	var req causal.JobRequest
	if decode(w, r, &req) {
		job, err := s.causal.CreateJob(r.Context(), req)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusAccepted, job)
	}
}

func (s *Server) getCausalJob(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/causal/jobs/")
	job, ok := s.causal.GetJob(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func (s *Server) seedDemo(w http.ResponseWriter, r *http.Request) {
	SeedDemo(s.payments, s.games)
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "seeded",
		"events": s.store.Count(),
	})
}

func decode(w http.ResponseWriter, r *http.Request, out any) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(out); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func withJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}
