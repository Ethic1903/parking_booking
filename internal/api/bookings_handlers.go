package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"parking_booking/internal/pkg/models"
)

func (s *Server) handleBookings(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	switch r.Method {
	case http.MethodGet:
		var filter models.BookingFilter
		if raw := r.URL.Query().Get("spot_id"); raw != "" {
			parsed, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid spot_id")
				return
			}
			filter.SpotID = &parsed
		}
		if raw := r.URL.Query().Get("user_id"); raw != "" {
			parsed, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid user_id")
				return
			}
			filter.UserID = &parsed
		}
		filter.Status = r.URL.Query().Get("status")
		if hasRole(claims.Role, models.RoleDriver) {
			filter.UserID = &claims.UserID
		}

		bookings, err := s.svc.ListBookings(r.Context(), filter)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, bookings)
	case http.MethodPost:
		if !hasRole(claims.Role, models.RoleAdmin, models.RoleOperator, models.RoleDriver) {
			writeError(w, http.StatusForbidden, "insufficient role")
			return
		}
		var req struct {
			SpotID       int64  `json:"spot_id"`
			VehiclePlate string `json:"vehicle_plate"`
			StartTime    string `json:"start_time"`
			EndTime      string `json:"end_time"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		startTime, err := time.Parse(time.RFC3339, req.StartTime)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid start_time")
			return
		}
		endTime, err := time.Parse(time.RFC3339, req.EndTime)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid end_time")
			return
		}
		booking, err := s.svc.CreateBooking(r.Context(), models.Booking{
			SpotID:       req.SpotID,
			UserID:       claims.UserID,
			VehiclePlate: req.VehiclePlate,
			StartTime:    startTime,
			EndTime:      endTime,
		})
		if err != nil {
			switch {
			case errors.Is(err, models.ErrNotFound):
				writeError(w, http.StatusNotFound, "spot not found")
			case errors.Is(err, models.ErrConflict):
				writeError(w, http.StatusConflict, "spot unavailable")
			default:
				writeError(w, http.StatusBadRequest, err.Error())
			}
			return
		}
		writeJSON(w, http.StatusCreated, booking)
		publishEvent(s.hub, "booking.created", booking)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleBookingByID(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseIDFromPath(r.URL.Path, "/api/bookings/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodDelete:
		if hasRole(claims.Role, models.RoleDriver) {
			booking, err := s.svc.GetBookingByID(r.Context(), id)
			if err != nil {
				if errors.Is(err, models.ErrNotFound) {
					writeError(w, http.StatusNotFound, "booking not found")
					return
				}
				writeError(w, http.StatusInternalServerError, "fetch failed")
				return
			}
			if booking.UserID != claims.UserID {
				writeError(w, http.StatusForbidden, "not your booking")
				return
			}
		}
		if err := s.svc.CancelBooking(r.Context(), id); err != nil {
			if errors.Is(err, models.ErrNotFound) {
				writeError(w, http.StatusNotFound, "booking not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "cancel failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		publishEvent(s.hub, "booking.cancelled", map[string]interface{}{"id": id})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
