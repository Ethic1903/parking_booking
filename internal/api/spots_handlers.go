package api

import (
	"errors"
	"net/http"
	"strconv"

	"parking_booking/internal/pkg/models"
)

func (s *Server) handleSpots(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	switch r.Method {
	case http.MethodGet:
		var lotID *int64
		if raw := r.URL.Query().Get("lot_id"); raw != "" {
			parsed, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid lot_id")
				return
			}
			lotID = &parsed
		}
		spots, err := s.svc.ListSpots(r.Context(), lotID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "list spots failed")
			return
		}
		writeJSON(w, http.StatusOK, spots)
	case http.MethodPost:
		if !hasRole(claims.Role, models.RoleAdmin, models.RoleOperator) {
			writeError(w, http.StatusForbidden, "insufficient role")
			return
		}
		var req struct {
			LotID  int64  `json:"lot_id"`
			Label  string `json:"label"`
			Status string `json:"status"`
			Level  string `json:"level"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		spot, err := s.svc.CreateSpot(r.Context(), models.ParkingSpot{
			LotID:  req.LotID,
			Label:  req.Label,
			Status: req.Status,
			Level:  req.Level,
		})
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, spot)
		publishEvent(s.hub, "spot.created", spot)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleSpotByID(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseIDFromPath(r.URL.Path, "/api/spots/")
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
			LotID  int64  `json:"lot_id"`
			Label  string `json:"label"`
			Status string `json:"status"`
			Level  string `json:"level"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.svc.UpdateSpot(r.Context(), id, models.ParkingSpot{
			LotID:  req.LotID,
			Label:  req.Label,
			Status: req.Status,
			Level:  req.Level,
		}); err != nil {
			switch {
			case errors.Is(err, models.ErrNotFound):
				writeError(w, http.StatusNotFound, "spot not found")
			default:
				writeError(w, http.StatusBadRequest, err.Error())
			}
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		publishEvent(s.hub, "spot.updated", map[string]interface{}{"id": id})
	case http.MethodDelete:
		if !hasRole(claims.Role, models.RoleAdmin) {
			writeError(w, http.StatusForbidden, "admin only")
			return
		}
		if err := s.svc.DeleteSpot(r.Context(), id); err != nil {
			if errors.Is(err, models.ErrNotFound) {
				writeError(w, http.StatusNotFound, "spot not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "delete failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		publishEvent(s.hub, "spot.deleted", map[string]interface{}{"id": id})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
