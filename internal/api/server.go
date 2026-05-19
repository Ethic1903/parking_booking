package api

import (
	"context"
	"net/http"
	"strings"

	"parking_booking/internal/config"
	"parking_booking/internal/pkg/auth"
	"parking_booking/internal/pkg/models"
	svcspec "parking_booking/internal/pkg/service/spec"
)

type Server struct {
	cfg config.Config
	svc svcspec.Service
	hub *Hub
}

type ctxKey string

const ctxKeyClaims ctxKey = "claims"

func NewServer(cfg config.Config, svc svcspec.Service, hub *Hub) *Server {
	return &Server{cfg: cfg, svc: svc, hub: hub}
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/ws/updates", s.handleWS)

	mux.HandleFunc("/api/login", s.handleLogin)
	mux.HandleFunc("/api/me", s.withAuth(s.handleMe))
	mux.HandleFunc("/api/users", s.withAuth(s.handleUsers))
	mux.HandleFunc("/api/users/", s.withAuth(s.handleUserByID))
	mux.HandleFunc("/api/lots", s.withAuth(s.handleLots))
	mux.HandleFunc("/api/lots/", s.withAuth(s.handleLotByID))
	mux.HandleFunc("/api/spots", s.withAuth(s.handleSpots))
	mux.HandleFunc("/api/spots/", s.withAuth(s.handleSpotByID))
	mux.HandleFunc("/api/bookings", s.withAuth(s.handleBookings))
	mux.HandleFunc("/api/bookings/", s.withAuth(s.handleBookingByID))

	s.registerStatic(mux)
}

func (s *Server) CORSMiddleware(next http.Handler) http.Handler {
	allowed := parseAllowedOrigins(s.cfg.CORSOrigin)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && isOriginAllowed(origin, allowed) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func parseAllowedOrigins(value string) []string {
	parts := strings.Split(value, ",")
	var origins []string
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin != "" {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 0 {
		origins = append(origins, "*")
	}
	return origins
}

func isOriginAllowed(origin string, allowed []string) bool {
	for _, item := range allowed {
		if item == "*" || item == origin {
			return true
		}
	}
	return false
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeError(w, http.StatusUnauthorized, "missing authorization")
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeError(w, http.StatusUnauthorized, "invalid authorization")
			return
		}
		claims, err := auth.ParseJWT(s.cfg.JWTSecret, parts[1])
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}
		ctx := context.WithValue(r.Context(), ctxKeyClaims, claims)
		next(w, r.WithContext(ctx))
	}
}

func getClaims(r *http.Request) *auth.Claims {
	claims, ok := r.Context().Value(ctxKeyClaims).(*auth.Claims)
	if !ok {
		return nil
	}
	return claims
}

func hasRole(role string, allowed ...string) bool {
	normalized := models.NormalizeRole(role)
	for _, item := range allowed {
		if normalized == item {
			return true
		}
	}
	return false
}
