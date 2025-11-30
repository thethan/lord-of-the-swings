// internal/auth/google.go
package auth

import (
	"context"
	"encoding/json"
	"github.com/thethan/golfscore/internal/log"
	"net/http"

	"google.golang.org/api/idtoken"
)

type GoogleLoginRequest struct {
	IDToken string `json:"idToken"`
}

type UserStore interface {
	// Implement this on your DB layer
	FindOrCreateByGoogle(ctx context.Context, email, googleSub string) (UserID, error)
}

type GoogleAuthHandler struct {
	logger         *log.Logger
	googleClientID string
	jwtMgr         *JWTManager
	users          UserStore
}

func NewGoogleAuthHandler(logger *log.Logger, googleClientID string, jwtMgr *JWTManager, users UserStore) *GoogleAuthHandler {
	return &GoogleAuthHandler{
		logger:         logger,
		googleClientID: googleClientID,
		jwtMgr:         jwtMgr,
		users:          users,
	}
}

func (h *GoogleAuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req GoogleLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.IDToken == "" {
		http.Error(w, "idToken required", http.StatusBadRequest)
		return
	}

	payload, err := idtoken.Validate(r.Context(), req.IDToken, h.googleClientID)
	if err != nil {
		http.Error(w, "invalid Google token", http.StatusUnauthorized)
		return
	}

	email, _ := payload.Claims["email"].(string)
	sub, _ := payload.Claims["sub"].(string)
	if email == "" || sub == "" {
		http.Error(w, "Google token missing email/sub", http.StatusUnauthorized)
		return
	}

	userID, err := h.users.FindOrCreateByGoogle(r.Context(), email, sub)
	if err != nil {
		h.logger.Error("could not find nor create by google", "error", err.Error(), "email", email)
		http.Error(w, "could not load user", http.StatusInternalServerError)
		return
	}

	jwtStr, err := h.jwtMgr.Sign(userID)
	if err != nil {
		http.Error(w, "could not sign token", http.StatusInternalServerError)
		return
	}

	type resp struct {
		Token string `json:"token"`
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp{Token: jwtStr})
}
