package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/thethan/golfscore/internal/config"

	"github.com/thethan/golfscore/internal/auth"
	"github.com/thethan/golfscore/internal/log"
	"github.com/thethan/golfscore/internal/rounds"
	"github.com/thethan/golfscore/internal/voiceevents"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

// configIface is a narrow view of config.Config needed by the server.
type configIface interface {
	// HTTPAddr is the address the HTTP server should bind to (e.g. ":8080").
}

// Server wraps http.Server so we can start/stop it cleanly.
type Server struct {
	httpServer *http.Server
	logger     *log.Logger
}

// New builds an HTTP server with routes mounted under /api.
func New(
	logger *log.Logger,
	cfg *config.Config,
	roundSvc rounds.Service,
	voiceSvc voiceevents.Service,
	userStore auth.UserStore,
) *Server {
	// inject this in rather than

	// set expiry at 2h
	jwtMgr := auth.NewJWTManager(logger,
		auth.JWTConfig{
			Secret:     cfg.JWTSecret,
			Expiration: cfg.JWTExpiry,
		})

	googleAuth := auth.NewGoogleAuthHandler(logger, cfg.GoogleClientID, jwtMgr, userStore)

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(requestLogger(logger))

	// Public auth route (CORS only)
	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/google", googleAuth.HandleLogin)
	})

	// Protected routes: request logging + JWT auth
	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware(jwtMgr))

		r.Route("/api", func(r chi.Router) {
			r.Get("/rounds", handleListRounds(logger, roundSvc))
			r.Post("/rounds", handleCreateRound(logger, roundSvc))
			r.Get("/rounds/{id}", handleGetRound(roundSvc))
			r.Post("/voice-events", handleVoiceEvent(voiceSvc))
			r.Get("/rounds/{id}/activity", handleGetRoundActivity(logger, voiceSvc))
		})
	})

	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: r,
	}

	return &Server{httpServer: srv, logger: logger}
}

// Start starts the HTTP server.
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Stop gracefully shuts down the HTTP server.
func (s *Server) Stop(ctx context.Context) error {
	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return s.httpServer.Shutdown(ctxTimeout)
}

// createRoundRequest is the JSON payload for POST /api/rounds.
type createRoundRequest struct {
	CourseName string    `json:"courseName"`
	TeeTime    time.Time `json:"teeTime"`
	Holes      int       `json:"holes"`
}

// handleCreateRound creates a new round for the authenticated user.
func handleCreateRound(logger *log.Logger, svc rounds.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := auth.UserIDFromContext(r.Context())

		var req createRoundRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		rd, err := svc.CreateRound(r.Context(), userID, rounds.CreateRoundReq{
			CourseName: req.CourseName,
			TeeTime:    req.TeeTime,
			Holes:      req.Holes,
		})
		if err != nil {
			logger.Error("could not save round", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusCreated, rd)
	}
}

// handleListRounds creates a new round for the authenticated user.
func handleListRounds(logger *log.Logger, svc rounds.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Defaults
		limit := 10
		offset := 0

		// Parse query params: /api/rounds?limit=20&amp;offset=40
		q := r.URL.Query()
		if lStr := q.Get("limit"); lStr != "" {
			if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
				limit = l
			} else {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}
		}
		if oStr := q.Get("offset"); oStr != "" {
			if o, err := strconv.Atoi(oStr); err == nil && o >= 0 {
				offset = o
			} else {
				http.Error(w, "invalid offset", http.StatusBadRequest)
				return
			}
		}

		userID := auth.UserIDFromContext(r.Context())

		rd, err := svc.GetRounds(r.Context(), userID, limit, offset)
		if err != nil {
			logger.Error("could not list rounds", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, rd)
	}
}

// handleGetRound returns a round and all holes for the authenticated user.
func handleGetRound(svc rounds.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := auth.UserIDFromContext(r.Context())
		id := chi.URLParam(r, "id")

		rd, err := svc.GetRound(r.Context(), userID, id)
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if rd == nil {
			http.NotFound(w, r)
			return
		}

		writeJSON(w, http.StatusOK, rd)
	}
}

// voiceEventRequest is the JSON payload for POST /api/voice-events.
type voiceEventRequest struct {
	RoundID string `json:"roundId"`
	Text    string `json:"text"`
}

// handleVoiceEvent accepts a text transcription, parses it and updates
// the corresponding round state.
func handleVoiceEvent(svc voiceevents.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := auth.UserIDFromContext(r.Context())

		var req voiceEventRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if req.RoundID == "" || req.Text == "" {
			http.Error(w, "roundId and text required", http.StatusBadRequest)
			return
		}

		if err := svc.HandleVoice(r.Context(), userID, req.RoundID, req.Text); err != nil {
			// Parsing / validation errors are surfaced as 422.
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// handleGetRoundActivity returns the voice_events timeline for the round.
func handleGetRoundActivity(logger *log.Logger, svc voiceevents.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := auth.UserIDFromContext(r.Context())
		roundID := chi.URLParam(r, "id")

		evs, err := svc.ListForRound(r.Context(), userID, roundID)
		if err != nil {
			logger.Error("could not list rounds", "error", err.Error())
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, evs)
	}
}

// writeJSON is a small helper that writes JSON responses.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
