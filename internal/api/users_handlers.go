package api

import (
	"errors"
	"net/http"

	"parking_booking/internal/pkg/models"
)

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil || !hasRole(claims.Role, models.RoleAdmin) {
		writeError(w, http.StatusForbidden, "admin only")
		return
	}

	switch r.Method {
	case http.MethodGet:
		users, err := s.svc.ListUsers(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "list users failed")
			return
		}
		writeJSON(w, http.StatusOK, users)
	case http.MethodPost:
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
			Role     string `json:"role"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		user, err := s.svc.CreateUser(r.Context(), req.Username, req.Password, req.Role)
		if err != nil {
			switch {
			case errors.Is(err, models.ErrInvalidRole):
				writeError(w, http.StatusBadRequest, err.Error())
			case errors.Is(err, models.ErrConflict):
				writeError(w, http.StatusConflict, "username already exists")
			default:
				writeError(w, http.StatusBadRequest, err.Error())
			}
			return
		}
		writeJSON(w, http.StatusCreated, user)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleUserByID(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil || !hasRole(claims.Role, models.RoleAdmin) {
		writeError(w, http.StatusForbidden, "admin only")
		return
	}

	id, err := parseIDFromPath(r.URL.Path, "/api/users/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var req struct {
			Role string `json:"role"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.svc.UpdateUserRole(r.Context(), id, req.Role); err != nil {
			switch {
			case errors.Is(err, models.ErrInvalidRole):
				writeError(w, http.StatusBadRequest, err.Error())
			case errors.Is(err, models.ErrNotFound):
				writeError(w, http.StatusNotFound, "user not found")
			default:
				writeError(w, http.StatusBadRequest, err.Error())
			}
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	case http.MethodDelete:
		if id == claims.UserID {
			writeError(w, http.StatusBadRequest, "cannot delete current user")
			return
		}
		if err := s.svc.DeleteUser(r.Context(), id); err != nil {
			if errors.Is(err, models.ErrNotFound) {
				writeError(w, http.StatusNotFound, "user not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "delete failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
