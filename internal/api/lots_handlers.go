package api

import (
	"errors"
	"net/http"

	"parking_booking/internal/pkg/models"
)

func (s *Server) handleLots(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	switch r.Method {
	case http.MethodGet:
		lots, err := s.svc.ListLots(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "list lots failed")
			return
		}
		writeJSON(w, http.StatusOK, lots)
	case http.MethodPost:
		if !hasRole(claims.Role, models.RoleAdmin, models.RoleOperator) {
			writeError(w, http.StatusForbidden, "insufficient role")
			return
		}
		var req struct {
			Name     string `json:"name"`
			Address  string `json:"address"`
			City     string `json:"city"`
			Capacity int    `json:"capacity"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		lot, err := s.svc.CreateLot(r.Context(), models.ParkingLot{
			Name:     req.Name,
			Address:  req.Address,
			City:     req.City,
			Capacity: req.Capacity,
		})
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, lot)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleLotByID(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseIDFromPath(r.URL.Path, "/api/lots/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodPut:
		if !hasRole(claims.Role, models.RoleAdmin, models.RoleOperator) {
			writeError(w, http.StatusForbidden, "insufficient role")
			return
		}
		var req struct {
			Name     string `json:"name"`
			Address  string `json:"address"`
			City     string `json:"city"`
			Capacity int    `json:"capacity"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.svc.UpdateLot(r.Context(), id, models.ParkingLot{
			Name:     req.Name,
			Address:  req.Address,
			City:     req.City,
			Capacity: req.Capacity,
		}); err != nil {
			switch {
			case errors.Is(err, models.ErrNotFound):
				writeError(w, http.StatusNotFound, "lot not found")
			default:
				writeError(w, http.StatusBadRequest, err.Error())
			}
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	case http.MethodDelete:
		if !hasRole(claims.Role, models.RoleAdmin) {
			writeError(w, http.StatusForbidden, "admin only")
			return
		}
		if err := s.svc.DeleteLot(r.Context(), id); err != nil {
			if errors.Is(err, models.ErrNotFound) {
				writeError(w, http.StatusNotFound, "lot not found")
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
